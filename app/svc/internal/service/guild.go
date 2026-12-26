package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"connectrpc.com/connect"
	fitterv1 "github.com/fitter/svc/gen/fitter/v1"
	"github.com/fitter/svc/internal/auth"
	"github.com/fitter/svc/internal/db"
	"github.com/fitter/svc/internal/sports"
	"github.com/google/uuid"
)

const (
	maxGuildName        = 80
	maxGuildDescription = 500
)

var guildRoles = map[string]fitterv1.GuildRole{
	"founder": fitterv1.GuildRole_GUILD_ROLE_FOUNDER,
	"officer": fitterv1.GuildRole_GUILD_ROLE_OFFICER,
	"member":  fitterv1.GuildRole_GUILD_ROLE_MEMBER,
}

// focusSports validates the requested sport groups and returns them once each, in catalog order.
func focusSports(requested []string) ([]string, error) {
	for _, s := range requested {
		if !sports.ValidGroup(s) {
			return nil, fmt.Errorf("unknown focus sport %q", s)
		}
	}
	var out []string
	for _, g := range sports.Groups() {
		if slices.Contains(requested, string(g.Group)) {
			out = append(out, string(g.Group))
		}
	}
	if len(out) == 0 {
		return nil, errors.New("pick at least one focus sport")
	}
	return out, nil
}

// guildProtos attaches focus sports and member counts to guild rows, and returns the members by guild.
func (s *GuildService) guildProtos(ctx context.Context, guilds []db.Guild) ([]*fitterv1.Guild, map[string][]*fitterv1.GuildMember, error) {
	ids := make([]string, len(guilds))
	for i, g := range guilds {
		ids[i] = g.ID
	}
	sportRows, err := s.Queries.ListGuildFocusSports(ctx, ids)
	if err != nil {
		return nil, nil, err
	}
	memberRows, err := s.Queries.ListGuildMembers(ctx, ids)
	if err != nil {
		return nil, nil, err
	}
	sportsByGuild := map[string][]string{}
	for _, r := range sportRows {
		sportsByGuild[r.GuildID] = append(sportsByGuild[r.GuildID], r.SportGroup)
	}
	members := map[string][]*fitterv1.GuildMember{}
	for _, m := range memberRows {
		members[m.GuildID] = append(members[m.GuildID], &fitterv1.GuildMember{
			UserId: m.UserID, Name: m.UserName, AvatarUrl: m.UserAvatarUrl, Role: guildRoles[m.Role],
		})
	}
	out := make([]*fitterv1.Guild, len(guilds))
	for i, g := range guilds {
		order := sportGroupOrder()
		slices.SortFunc(sportsByGuild[g.ID], func(a, b string) int { return order[a] - order[b] })
		out[i] = &fitterv1.Guild{
			Id:          g.ID,
			Name:        g.Name,
			Description: g.Description,
			FocusSports: sportsByGuild[g.ID],
			CreatedAt:   unixToTimestamp(g.CreatedAt),
			MemberCount: int32(len(members[g.ID])),
		}
	}
	return out, members, nil
}

func (s *GuildService) CreateGuild(ctx context.Context, req *connect.Request[fitterv1.CreateGuildRequest]) (*connect.Response[fitterv1.CreateGuildResponse], error) {
	userID, ok := auth.UserIDFromContext(ctx)
	if !ok {
		return nil, connect.NewError(connect.CodeUnauthenticated, errors.New("missing user"))
	}
	name := strings.TrimSpace(req.Msg.GetName())
	description := strings.TrimSpace(req.Msg.GetDescription())
	if name == "" || utf8.RuneCountInString(name) > maxGuildName {
		return nil, connect.NewError(connect.CodeInvalidArgument, fmt.Errorf("name must be 1 to %d characters", maxGuildName))
	}
	if utf8.RuneCountInString(description) > maxGuildDescription {
		return nil, connect.NewError(connect.CodeInvalidArgument, fmt.Errorf("description is limited to %d characters", maxGuildDescription))
	}
	focus, err := focusSports(req.Msg.GetFocusSports())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	g, err := s.createGuildTx(ctx, userID, name, description, focus)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	out, _, err := s.guildProtos(ctx, []db.Guild{g})
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	return connect.NewResponse(&fitterv1.CreateGuildResponse{Guild: out[0]}), nil
}

// createGuildTx writes the guild, its focus sports and its founder together or not at all.
func (s *GuildService) createGuildTx(ctx context.Context, founderID, name, description string, focus []string) (db.Guild, error) {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return db.Guild{}, err
	}
	defer tx.Rollback()
	qtx := s.Queries.WithTx(tx)

	now := time.Now().Unix()
	g, err := qtx.CreateGuild(ctx, db.CreateGuildParams{ID: uuid.NewString(), Name: name, Description: description, CreatedAt: now})
	if err != nil {
		return db.Guild{}, err
	}
	for _, sport := range focus {
		if err := qtx.AddGuildFocusSport(ctx, db.AddGuildFocusSportParams{GuildID: g.ID, SportGroup: sport}); err != nil {
			return db.Guild{}, err
		}
	}
	if err := qtx.AddGuildMember(ctx, db.AddGuildMemberParams{GuildID: g.ID, UserID: founderID, Role: "founder", JoinedAt: now}); err != nil {
		return db.Guild{}, err
	}
	return g, tx.Commit()
}

func (s *GuildService) GetGuild(ctx context.Context, req *connect.Request[fitterv1.GetGuildRequest]) (*connect.Response[fitterv1.GetGuildResponse], error) {
	userID, ok := auth.UserIDFromContext(ctx)
	if !ok {
		return nil, connect.NewError(connect.CodeUnauthenticated, errors.New("missing user"))
	}
	g, err := s.Queries.GetGuildForMember(ctx, db.GetGuildForMemberParams{ID: req.Msg.GetGuildId(), UserID: userID})
	if errors.Is(err, sql.ErrNoRows) {
		return nil, connect.NewError(connect.CodeNotFound, errors.New("guild not found"))
	}
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	out, members, err := s.guildProtos(ctx, []db.Guild{g})
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	return connect.NewResponse(&fitterv1.GetGuildResponse{Guild: out[0], Members: members[g.ID]}), nil
}

func (s *GuildService) ListMyGuilds(ctx context.Context, req *connect.Request[fitterv1.ListMyGuildsRequest]) (*connect.Response[fitterv1.ListMyGuildsResponse], error) {
	userID, ok := auth.UserIDFromContext(ctx)
	if !ok {
		return nil, connect.NewError(connect.CodeUnauthenticated, errors.New("missing user"))
	}
	rows, err := s.Queries.ListGuildsForUser(ctx, userID)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	out, _, err := s.guildProtos(ctx, rows)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	return connect.NewResponse(&fitterv1.ListMyGuildsResponse{Guilds: out}), nil
}

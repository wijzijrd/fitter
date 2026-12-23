package service_test

import (
	"slices"
	"strings"
	"testing"

	"connectrpc.com/connect"
	fitterv1 "github.com/fitter/svc/gen/fitter/v1"
	"github.com/fitter/svc/internal/service"
)

func TestGuildCreateListGet(t *testing.T) {
	deps := newDeps(t)
	svc := service.NewGuildService(deps)
	ana := seedUser(t, deps.Queries, "ana")
	bo := seedUser(t, deps.Queries, "bo")

	created, err := svc.CreateGuild(ctxAs(ana.ID), connect.NewRequest(&fitterv1.CreateGuildRequest{
		Name: "  Dawn crew ", FocusSports: []string{"strength", "run", "run"},
	}))
	if err != nil {
		t.Fatal(err)
	}
	g := created.Msg.GetGuild()
	if g.GetName() != "Dawn crew" || !slices.Equal(g.GetFocusSports(), []string{"run", "strength"}) || g.GetMemberCount() != 1 {
		t.Fatalf("created guild = %+v", g)
	}

	mine, err := svc.ListMyGuilds(ctxAs(ana.ID), connect.NewRequest(&fitterv1.ListMyGuildsRequest{}))
	if err != nil || len(mine.Msg.GetGuilds()) != 1 {
		t.Fatalf("founder list = %v, %v", mine, err)
	}
	got, err := svc.GetGuild(ctxAs(ana.ID), connect.NewRequest(&fitterv1.GetGuildRequest{GuildId: g.GetId()}))
	if err != nil {
		t.Fatal(err)
	}
	m := got.Msg.GetMembers()
	if len(m) != 1 || m[0].GetUserId() != ana.ID || m[0].GetRole() != fitterv1.GuildRole_GUILD_ROLE_FOUNDER {
		t.Fatalf("members = %+v", m)
	}

	// A stranger sees neither the guild in their list nor the guild itself.
	theirs, err := svc.ListMyGuilds(ctxAs(bo.ID), connect.NewRequest(&fitterv1.ListMyGuildsRequest{}))
	if err != nil || len(theirs.Msg.GetGuilds()) != 0 {
		t.Fatalf("stranger list = %v, %v", theirs, err)
	}
	_, err = svc.GetGuild(ctxAs(bo.ID), connect.NewRequest(&fitterv1.GetGuildRequest{GuildId: g.GetId()}))
	if connect.CodeOf(err) != connect.CodeNotFound {
		t.Fatalf("stranger get: %v", err)
	}
}

func TestCreateGuildRefusals(t *testing.T) {
	deps := newDeps(t)
	svc := service.NewGuildService(deps)
	ana := seedUser(t, deps.Queries, "ana")

	for name, req := range map[string]*fitterv1.CreateGuildRequest{
		"no focus sport": {Name: "Crew"},
		"unknown sport":  {Name: "Crew", FocusSports: []string{"run", "quidditch"}},
		"blank name":     {Name: "  ", FocusSports: []string{"run"}},
		"long name":      {Name: strings.Repeat("x", 81), FocusSports: []string{"run"}},
		"long text":      {Name: "Crew", Description: strings.Repeat("x", 501), FocusSports: []string{"run"}},
	} {
		if _, err := svc.CreateGuild(ctxAs(ana.ID), connect.NewRequest(req)); connect.CodeOf(err) != connect.CodeInvalidArgument {
			t.Errorf("%s: %v", name, err)
		}
	}
}

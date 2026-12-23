package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sort"
	"time"

	"connectrpc.com/connect"
	fitterv1 "github.com/fitter/svc/gen/fitter/v1"
	"github.com/fitter/svc/internal/auth"
	"github.com/fitter/svc/internal/db"
	"github.com/fitter/svc/internal/metrics"
	"github.com/fitter/svc/internal/progress"
	"github.com/fitter/svc/internal/sports"
)

// requireAdmin errors unless the current request's role (looked up fresh
// from the DB per request by the auth interceptor, not from the JWT) is
// 'admin'. No admin-gated RPC exists yet (that's a later task); this is
// pure plumbing for those RPCs to call.
func requireAdmin(ctx context.Context) error {
	role, ok := auth.RoleFromContext(ctx)
	if !ok || role != "admin" {
		return connect.NewError(connect.CodePermissionDenied, errors.New("admin role required"))
	}
	return nil
}

// requireMember loads the campaign and errors unless the current user is a member —
// campaign feed/leaderboard/timeline are visible only to joined members.
func (s *FeedService) requireMember(ctx context.Context, campaignID string) (db.Campaign, string, error) {
	userID, ok := auth.UserIDFromContext(ctx)
	if !ok {
		return db.Campaign{}, "", connect.NewError(connect.CodeUnauthenticated, errors.New("missing user"))
	}
	c, err := s.Queries.GetCampaign(ctx, campaignID)
	if errors.Is(err, sql.ErrNoRows) {
		return db.Campaign{}, "", connect.NewError(connect.CodeNotFound, errors.New("campaign not found"))
	}
	if err != nil {
		return db.Campaign{}, "", connect.NewError(connect.CodeInternal, err)
	}
	joined, err := s.Queries.IsCampaignMember(ctx, db.IsCampaignMemberParams{CampaignID: campaignID, UserID: userID})
	if err != nil {
		return db.Campaign{}, "", connect.NewError(connect.CodeInternal, err)
	}
	if !joined {
		return db.Campaign{}, "", connect.NewError(connect.CodePermissionDenied, errors.New("must join campaign to view it"))
	}
	return c, userID, nil
}

func (s *FeedService) GetCampaignFeed(ctx context.Context, req *connect.Request[fitterv1.GetCampaignFeedRequest]) (*connect.Response[fitterv1.GetCampaignFeedResponse], error) {
	c, userID, err := s.requireMember(ctx, req.Msg.GetCampaignId())
	if err != nil {
		return nil, err
	}
	member, err := s.Queries.GetCampaignMember(ctx, db.GetCampaignMemberParams{CampaignID: c.ID, UserID: userID})
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	members, err := s.Queries.ListCampaignMembers(ctx, c.ID)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	out, err := s.feedActivities(ctx, memberIDs(members), c.StartDate, c.EndDate)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	resp := &fitterv1.GetCampaignFeedResponse{Activities: out}
	if member.FeedSeenAt.Valid {
		resp.SeenAt = unixToTimestamp(member.FeedSeenAt.Int64)
	}
	return connect.NewResponse(resp), nil
}

func memberIDs(members []db.ListCampaignMembersRow) []string {
	ids := make([]string, len(members))
	for i, m := range members {
		ids[i] = m.UserID
	}
	return ids
}

// feedActivities is the feed of these users over [from, to], newest first.
func (s *FeedService) feedActivities(ctx context.Context, userIDs []string, from, to int64) ([]*fitterv1.FeedActivity, error) {
	rows, err := s.Queries.ListFeedActivities(ctx, db.ListFeedActivitiesParams{
		UserIds:   userIDs,
		StartFrom: from,
		StartTo:   to,
	})
	if err != nil {
		return nil, err
	}
	var manualIDs []int64
	for _, r := range rows {
		if r.StravaActivityID < 0 {
			manualIDs = append(manualIDs, r.StravaActivityID)
		}
	}
	blocks, _, err := loadBlocks(ctx, s.Queries, manualIDs)
	if err != nil {
		return nil, err
	}
	out := make([]*fitterv1.FeedActivity, 0, len(rows))
	for _, r := range rows {
		out = append(out, &fitterv1.FeedActivity{
			UserId:           r.UserID,
			UserName:         r.UserName,
			UserAvatarUrl:    r.UserAvatarUrl,
			Type:             r.Type,
			DistanceM:        r.DistanceM,
			ElevationM:       r.ElevationM,
			MovingTimeS:      r.MovingTimeS,
			StartDate:        unixToTimestamp(r.StartDate),
			Name:             r.Name,
			StravaActivityId: r.StravaActivityID,
			SportType:        r.SportType,
			SportGroup:       string(sports.GroupOf(r.SportType, r.Type)),
			AverageWatts:     nullFloatPtr(r.AverageWatts),
			SufferScore:      nullFloatPtr(r.SufferScore),
			Source:           r.Source,
			Blocks:           blocks[r.StravaActivityID],
		})
	}
	return out, nil
}

// MarkFeedSeen records that the caller has now looked at the campaign's feed, so the next view
// can tell what is new since.
func (s *FeedService) MarkFeedSeen(ctx context.Context, req *connect.Request[fitterv1.MarkFeedSeenRequest]) (*connect.Response[fitterv1.MarkFeedSeenResponse], error) {
	c, userID, err := s.requireMember(ctx, req.Msg.GetCampaignId())
	if err != nil {
		return nil, err
	}
	if err := s.Queries.MarkFeedSeen(ctx, db.MarkFeedSeenParams{CampaignID: c.ID, UserID: userID, FeedSeenAt: sql.NullInt64{Int64: time.Now().Unix(), Valid: true}}); err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	return connect.NewResponse(&fitterv1.MarkFeedSeenResponse{}), nil
}

// pooledActivities returns every campaign member's activities across the
// campaign's window (ordered by start_date ASC), sport-agnostic — used by
// both the leaderboard and the timeline's pooled total, which apply
// club-wide regardless of any individual member's goal sport.
func (s *FeedService) pooledActivities(ctx context.Context, c db.Campaign) ([]metrics.Activity, error) {
	members, err := s.Queries.ListCampaignMembers(ctx, c.ID)
	if err != nil {
		return nil, err
	}
	rows, err := s.Queries.ListActivitiesForUsersInRange(ctx, db.ListActivitiesForUsersInRangeParams{
		UserIds:   memberIDs(members),
		StartFrom: c.StartDate,
		StartTo:   c.EndDate,
	})
	if err != nil {
		return nil, err
	}
	acts := make([]metrics.Activity, len(rows))
	for i, r := range rows {
		acts[i] = metrics.FromDB(r)
	}
	if err := attachLifts(ctx, s.Queries, acts); err != nil {
		return nil, err
	}
	return acts, nil
}

// pooledTotal folds every member activity in the campaign window through
// the campaign metric's Accumulator, for use by both the leaderboard's
// pooled_progress_value and the timeline's running pooled series.
func (s *FeedService) pooledTotal(ctx context.Context, c db.Campaign) (def metrics.Def, acts []metrics.Activity, err error) {
	key := metrics.Key(c.Metric.String)
	def, ok, err := lookupMetric(ctx, s.Queries, key)
	if err != nil {
		return metrics.Def{}, nil, err
	}
	if !ok {
		return metrics.Def{}, nil, fmt.Errorf("campaign %s: unknown pooled metric %q", c.ID, c.Metric.String)
	}
	acts, err = s.pooledActivities(ctx, c)
	if err != nil {
		return metrics.Def{}, nil, err
	}
	return def, acts, nil
}

// pooledContributions splits an additive pooled total by member, largest first.
// Every member appears, with 0 when they added nothing. An average or maximum
// has no per-member share, so those metrics return nil.
func pooledContributions(def metrics.Def, acts []metrics.Activity, members []db.ListCampaignMembersRow) []*fitterv1.PooledContribution {
	if def.Aggregation != metrics.AggSum && def.Aggregation != metrics.AggCount {
		return nil
	}
	accs := make(map[string]metrics.Accumulator, len(members))
	for _, m := range members {
		accs[m.UserID] = def.NewAcc()
	}
	for _, a := range acts {
		if acc, ok := accs[a.UserID]; ok {
			acc.Add(a)
		}
	}
	out := make([]*fitterv1.PooledContribution, len(members))
	for i, m := range members {
		v, _, _ := accs[m.UserID].Result()
		out[i] = &fitterv1.PooledContribution{UserId: m.UserID, UserName: m.UserName, Value: v}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Value != out[j].Value {
			return out[i].Value > out[j].Value
		}
		if out[i].UserName != out[j].UserName {
			return out[i].UserName < out[j].UserName
		}
		return out[i].UserId < out[j].UserId
	})
	return out
}

// goalsWithUsers splits the joined rows into goals plus owner names and avatars by goal id.
func goalsWithUsers(goalRows []db.ListCampaignGoalsWithUsersRow) (goals []db.Goal, userNameByGoal, avatarByGoal map[string]string) {
	goals = make([]db.Goal, len(goalRows))
	userNameByGoal = make(map[string]string, len(goalRows))
	avatarByGoal = make(map[string]string, len(goalRows))
	for i, r := range goalRows {
		goals[i] = db.Goal{
			ID:          r.ID,
			UserID:      r.UserID,
			CampaignID:  r.CampaignID,
			Name:        r.Name,
			SportGroup:  r.SportGroup,
			SportType:   r.SportType,
			PeriodStart: r.PeriodStart,
			PeriodEnd:   r.PeriodEnd,
			CreatedAt:   r.CreatedAt,
			Recurrence:  r.Recurrence, // a habit must be scored as a habit, not as a running total
		}
		userNameByGoal[r.ID] = r.UserName
		avatarByGoal[r.ID] = r.UserAvatarUrl
	}
	return goals, userNameByGoal, avatarByGoal
}

// standings ranks these goals by sport group and kind, and their owners overall.
// win nil scores each goal over its whole period.
func (s *FeedService) standings(ctx context.Context, goals []db.Goal, userNameByGoal, avatarByGoal map[string]string, win *progress.Window) ([]*fitterv1.LeaderboardGroup, []*fitterv1.PersonStanding, error) {
	goalIDs := make([]string, len(goals))
	for i, g := range goals {
		goalIDs[i] = g.ID
	}

	clauseRows, err := s.Queries.ListGoalClausesForGoals(ctx, goalIDs)
	if err != nil {
		return nil, nil, err
	}
	clausesByGoal := make(map[string][]db.GoalClause, len(goals))
	for _, cl := range clauseRows {
		clausesByGoal[cl.GoalID] = append(clausesByGoal[cl.GoalID], cl)
	}
	progressClauses := make(map[string][]progress.Clause, len(goals))
	for gid, cls := range clausesByGoal {
		pc, err := clausesToProgress(ctx, s.Queries, cls)
		if err != nil {
			return nil, nil, err
		}
		progressClauses[gid] = pc
	}

	results, used, err := s.evaluateGoalsIn(ctx, goals, progressClauses, win)
	if err != nil {
		return nil, nil, err
	}
	// Goals the window drops (no overlap, or nothing to judge) leave the board.
	kept := goals[:0:0]
	for _, g := range goals {
		if _, ok := results[g.ID]; ok {
			kept = append(kept, g)
		}
	}
	goals = kept

	entriesByGroup := make(map[leaderboardGroupKey][]*fitterv1.LeaderboardEntry)
	for _, g := range goals {
		res := results[g.ID]
		key := leaderboardGroupKey{sport: goalGroupKey(g.SportGroup, g.SportType), kind: goalKindOf(g, clausesByGoal[g.ID])}
		entriesByGroup[key] = append(entriesByGroup[key], &fitterv1.LeaderboardEntry{
			UserId:                  g.UserID,
			UserName:                userNameByGoal[g.ID],
			UserAvatarUrl:           avatarByGoal[g.ID],
			GoalId:                  g.ID,
			GoalName:                g.Name,
			ProgressRatio:           res.Ratio,
			Satisfied:               res.Satisfied,
			Clauses:                 clauseResultsToProto(res.Clauses),
			ConsideredActivityCount: int32(res.ConsideredCount),
			ClauseDefs:              windowedClauseDefs(clausesByGoal[g.ID], used[g.ID], win != nil),
		})
	}

	order := sportGroupOrder()
	keys := make([]leaderboardGroupKey, 0, len(entriesByGroup))
	for k := range entriesByGroup {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if order[keys[i].sport] != order[keys[j].sport] {
			return order[keys[i].sport] < order[keys[j].sport]
		}
		return kindOrder[keys[i].kind] < kindOrder[keys[j].kind]
	})

	groups := make([]*fitterv1.LeaderboardGroup, 0, len(keys))
	for _, k := range keys {
		entries := entriesByGroup[k]
		sort.Slice(entries, func(i, j int) bool {
			if entries[i].ProgressRatio != entries[j].ProgressRatio {
				return entries[i].ProgressRatio > entries[j].ProgressRatio
			}
			if entries[i].Satisfied != entries[j].Satisfied {
				return entries[i].Satisfied
			}
			if entries[i].UserName != entries[j].UserName {
				return entries[i].UserName < entries[j].UserName
			}
			// Final tie-break: GoalId, so two goals from the same user with
			// an equal ratio in the same group still sort deterministically
			// across calls rather than relying on map/slice iteration order.
			return entries[i].GoalId < entries[j].GoalId
		})
		for i, e := range entries {
			e.Rank = int32(i + 1)
		}
		label := sportGroupLabel(k.sport)
		if kl := kindLabel[k.kind]; kl != "" {
			label += " · " + kl
		}
		groups = append(groups, &fitterv1.LeaderboardGroup{
			SportGroup:      k.sport,
			SportGroupLabel: label,
			Entries:         entries,
			GoalKind:        k.kind,
		})
	}

	return groups, rankPeople(goals, results, userNameByGoal, avatarByGoal), nil
}

func (s *FeedService) GetCampaignLeaderboard(ctx context.Context, req *connect.Request[fitterv1.GetCampaignLeaderboardRequest]) (*connect.Response[fitterv1.GetCampaignLeaderboardResponse], error) {
	c, _, err := s.requireMember(ctx, req.Msg.GetCampaignId())
	if err != nil {
		return nil, err
	}

	goalRows, err := s.Queries.ListCampaignGoalsWithUsers(ctx, sql.NullString{String: c.ID, Valid: true})
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}

	anchor := time.Now()
	if req.Msg.Anchor != nil {
		anchor = req.Msg.GetAnchor().AsTime()
	}
	win := leaderboardWindow(req.Msg.GetWindow(), anchor)
	goals, names, avatars := goalsWithUsers(goalRows)
	groups, people, err := s.standings(ctx, goals, names, avatars, win)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}

	resp := &fitterv1.GetCampaignLeaderboardResponse{Groups: groups, People: people}
	if win != nil {
		resp.WindowStart, resp.WindowEnd = unixToTimestamp(win.Start), unixToTimestamp(win.End)
	}
	if c.TargetValue.Valid && win == nil {
		def, acts, err := s.pooledTotal(ctx, c)
		if err != nil {
			return nil, connect.NewError(connect.CodeInternal, err)
		}
		acc := def.NewAcc()
		for _, a := range acts {
			acc.Add(a)
		}
		value, _, ok := acc.Result()
		if ok {
			target := c.TargetValue.Float64
			metricProto := keyToMetric(metrics.Key(c.Metric.String))
			resp.PooledProgressValue = &value
			resp.PooledTargetValue = &target
			resp.PooledMetric = &metricProto
			members, err := s.Queries.ListCampaignMembers(ctx, c.ID)
			if err != nil {
				return nil, connect.NewError(connect.CodeInternal, err)
			}
			resp.PooledContributions = pooledContributions(def, acts, members)
		}
		// !ok (e.g. a nullable pooled metric with zero contributing
		// activities): leave all three pooled fields unset, matching the
		// existing "omit all three when no target" pattern above, rather
		// than rendering a misleading pooled_progress_value = 0.
	}

	return connect.NewResponse(resp), nil
}

// timelineGroups walks each goal's running total over its period, one series per
// aggregate clause.
func (s *FeedService) timelineGroups(ctx context.Context, goals []db.Goal, userNameByGoal map[string]string) ([]*fitterv1.TimelineGroup, error) {
	goalIDs := make([]string, len(goals))
	for i, g := range goals {
		goalIDs[i] = g.ID
	}

	clauseRows, err := s.Queries.ListGoalClausesForGoals(ctx, goalIDs)
	if err != nil {
		return nil, err
	}
	clausesByGoal := make(map[string][]db.GoalClause, len(goals))
	for _, cl := range clauseRows {
		clausesByGoal[cl.GoalID] = append(clausesByGoal[cl.GoalID], cl)
	}

	actsByUser, err := s.batchActivitiesByUser(ctx, goals)
	if err != nil {
		return nil, err
	}

	seriesByGroup := make(map[timelineGroupKey][]*fitterv1.TimelineSeries)
	for _, g := range goals {
		sel := sports.Selector{Group: sports.Group(g.SportGroup.String), SportType: g.SportType.String}
		acts := actsByUser[g.UserID]
		filtered := make([]metrics.Activity, 0, len(acts))
		for _, a := range acts {
			if sports.Matches(sel, a.SportType, a.Type) && g.PeriodStart <= a.StartDate && a.StartDate <= g.PeriodEnd {
				filtered = append(filtered, a)
			}
		}

		for _, cl := range clausesByGoal[g.ID] {
			// SINGLE-scope clauses aren't cumulative; their state is already
			// fully captured in the leaderboard's ClauseProgress, so they
			// produce no timeline series.
			if cl.Scope != "aggregate" {
				continue
			}
			metricKey := metrics.Key(cl.Metric)
			def, ok, err := lookupMetric(ctx, s.Queries, metricKey)
			if err != nil {
				return nil, err
			}
			if !ok {
				// Defensive only: persisted clause rows have already passed
				// validateClauses. Skip rather than panic on a data bug.
				continue
			}
			def = clauseDef(def, cl)
			// Label combines the user, goal name, and metric so that a user
			// with two AGGREGATE clauses (even within the same sport group)
			// never produces two series with an identical label in the
			// chart legend/tooltip.
			series := &fitterv1.TimelineSeries{
				UserId:      g.UserID,
				Label:       fmt.Sprintf("%s — %s · %s", userNameByGoal[g.ID], g.Name, def.Label),
				GoalId:      g.ID,
				ClauseId:    cl.ID,
				Metric:      keyToMetric(metricKey),
				Comparator:  comparatorFromDB(cl.Comparator),
				TargetValue: cl.Value,
			}
			acc := def.NewAcc()
			for _, a := range filtered {
				acc.Add(a)
				value, _, ok := acc.Result()
				if !ok {
					// e.g. a nullable metric before any activity has
					// supplied it yet — skip rather than plot a phantom
					// zero.
					continue
				}
				series.Points = append(series.Points, &fitterv1.TimelinePoint{
					Date:  unixToTimestamp(a.StartDate),
					Value: value,
				})
			}
			// Grouped by (sport group, metric): two members in the same
			// sport group with different AGGREGATE metrics can't share a
			// y-axis, so they must land in separate TimelineGroups even
			// though goalGroupKey alone would bucket them together.
			key := timelineGroupKey{sportGroup: goalGroupKey(g.SportGroup, g.SportType), metric: metricKey}
			seriesByGroup[key] = append(seriesByGroup[key], series)
		}
	}

	order := sportGroupOrder()
	keys := make([]timelineGroupKey, 0, len(seriesByGroup))
	for k := range seriesByGroup {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if order[keys[i].sportGroup] != order[keys[j].sportGroup] {
			return order[keys[i].sportGroup] < order[keys[j].sportGroup]
		}
		return keys[i].metric < keys[j].metric
	})

	groups := make([]*fitterv1.TimelineGroup, 0, len(keys))
	for _, k := range keys {
		groups = append(groups, &fitterv1.TimelineGroup{
			SportGroup:      k.sportGroup,
			SportGroupLabel: sportGroupLabel(k.sportGroup),
			Series:          seriesByGroup[k],
		})
	}

	return groups, nil
}

// timelineGroupKey buckets timeline series by (sport group, metric): two
// members' goals in the same sport group but with different AGGREGATE
// metrics can't share a y-axis, so grouping by sport group alone (as the
// leaderboard does, via goalGroupKey) isn't specific enough here.
type timelineGroupKey struct {
	sportGroup string
	metric     metrics.Key
}

func (s *FeedService) GetCampaignTimeline(ctx context.Context, req *connect.Request[fitterv1.GetCampaignTimelineRequest]) (*connect.Response[fitterv1.GetCampaignTimelineResponse], error) {
	c, _, err := s.requireMember(ctx, req.Msg.GetCampaignId())
	if err != nil {
		return nil, err
	}

	goalRows, err := s.Queries.ListCampaignGoalsWithUsers(ctx, sql.NullString{String: c.ID, Valid: true})
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}

	goals, names, _ := goalsWithUsers(goalRows)
	groups, err := s.timelineGroups(ctx, goals, names)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}

	var pooled *fitterv1.TimelineSeries
	if c.TargetValue.Valid {
		def, acts, err := s.pooledTotal(ctx, c)
		if err != nil {
			return nil, connect.NewError(connect.CodeInternal, err)
		}
		pooled = &fitterv1.TimelineSeries{
			Label:       "Total",
			Metric:      keyToMetric(metrics.Key(c.Metric.String)),
			TargetValue: c.TargetValue.Float64,
		}
		acc := def.NewAcc()
		for _, a := range acts {
			acc.Add(a)
			value, _, ok := acc.Result()
			if !ok {
				continue
			}
			pooled.Points = append(pooled.Points, &fitterv1.TimelinePoint{
				Date:  unixToTimestamp(a.StartDate),
				Value: value,
			})
		}
	}

	return connect.NewResponse(&fitterv1.GetCampaignTimelineResponse{
		Groups:    groups,
		Pooled:    pooled,
		StartDate: unixToTimestamp(c.StartDate),
		EndDate:   unixToTimestamp(c.EndDate),
	}), nil
}

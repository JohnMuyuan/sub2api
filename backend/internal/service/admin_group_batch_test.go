package service

import (
	"context"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
	"github.com/stretchr/testify/require"
)

type batchGroupRepoMem struct {
	GroupRepository
	groups      map[int64]*Group
	bindings    map[int64]map[int64]struct{}
	nextID      int64
	updatedIDs  []int64
	boundCalls  map[int64][]int64
	unbindCalls map[int64][]int64
}

func newBatchGroupRepoMem(groups ...*Group) *batchGroupRepoMem {
	r := &batchGroupRepoMem{
		groups:      make(map[int64]*Group),
		bindings:    make(map[int64]map[int64]struct{}),
		nextID:      100,
		boundCalls:  make(map[int64][]int64),
		unbindCalls: make(map[int64][]int64),
	}
	for _, g := range groups {
		cp := *g
		cp.ModelAllowlist.Models = append([]string(nil), g.ModelAllowlist.Models...)
		r.groups[g.ID] = &cp
		r.bindings[g.ID] = make(map[int64]struct{})
	}
	return r
}

func (r *batchGroupRepoMem) Create(_ context.Context, group *Group) error {
	r.nextID++
	group.ID = r.nextID
	cp := *group
	cp.ModelAllowlist.Models = append([]string(nil), group.ModelAllowlist.Models...)
	r.groups[group.ID] = &cp
	r.bindings[group.ID] = make(map[int64]struct{})
	return nil
}

func (r *batchGroupRepoMem) GetByID(_ context.Context, id int64) (*Group, error) {
	g, ok := r.groups[id]
	if !ok {
		return nil, ErrGroupNotFound
	}
	cp := *g
	cp.ModelAllowlist.Models = append([]string(nil), g.ModelAllowlist.Models...)
	return &cp, nil
}

func (r *batchGroupRepoMem) GetByIDLite(ctx context.Context, id int64) (*Group, error) {
	return r.GetByID(ctx, id)
}

func (r *batchGroupRepoMem) Update(_ context.Context, group *Group) error {
	if _, ok := r.groups[group.ID]; !ok {
		return ErrGroupNotFound
	}
	cp := *group
	cp.ModelAllowlist.Models = append([]string(nil), group.ModelAllowlist.Models...)
	r.groups[group.ID] = &cp
	r.updatedIDs = append(r.updatedIDs, group.ID)
	return nil
}

func (r *batchGroupRepoMem) ExistsByName(_ context.Context, _ string) (bool, error) {
	return false, nil
}

func (r *batchGroupRepoMem) GetAccountCount(_ context.Context, groupID int64) (int64, int64, error) {
	n := int64(len(r.bindings[groupID]))
	return n, n, nil
}

func (r *batchGroupRepoMem) GetAccountIDsByGroupIDs(_ context.Context, groupIDs []int64) ([]int64, error) {
	seen := make(map[int64]struct{})
	var out []int64
	for _, gid := range groupIDs {
		for aid := range r.bindings[gid] {
			if _, ok := seen[aid]; !ok {
				seen[aid] = struct{}{}
				out = append(out, aid)
			}
		}
	}
	return out, nil
}

func (r *batchGroupRepoMem) BindAccountsToGroup(_ context.Context, groupID int64, accountIDs []int64) error {
	if r.bindings[groupID] == nil {
		r.bindings[groupID] = make(map[int64]struct{})
	}
	for _, aid := range accountIDs {
		r.bindings[groupID][aid] = struct{}{}
	}
	r.boundCalls[groupID] = append(r.boundCalls[groupID], accountIDs...)
	return nil
}

func (r *batchGroupRepoMem) UnbindAccountsFromGroup(_ context.Context, groupID int64, accountIDs []int64) (int64, error) {
	var affected int64
	for _, aid := range accountIDs {
		if _, ok := r.bindings[groupID][aid]; ok {
			delete(r.bindings[groupID], aid)
			affected++
		}
	}
	r.unbindCalls[groupID] = append(r.unbindCalls[groupID], accountIDs...)
	return affected, nil
}

func (r *batchGroupRepoMem) List(_ context.Context, _ pagination.PaginationParams) ([]Group, *pagination.PaginationResult, error) {
	return nil, &pagination.PaginationResult{}, nil
}

type batchAccountRepoMem struct {
	AccountRepository
	accounts map[int64]*Account
}

func newBatchAccountRepoMem(accounts ...*Account) *batchAccountRepoMem {
	r := &batchAccountRepoMem{accounts: make(map[int64]*Account)}
	for _, acc := range accounts {
		cp := *acc
		r.accounts[acc.ID] = &cp
	}
	return r
}

func (r *batchAccountRepoMem) GetByIDs(_ context.Context, ids []int64) ([]*Account, error) {
	out := make([]*Account, 0, len(ids))
	for _, id := range ids {
		if acc, ok := r.accounts[id]; ok {
			cp := *acc
			out = append(out, &cp)
		}
	}
	return out, nil
}

type batchAuthCacheInvalidatorSpy struct {
	invalidatedGroupIDs []int64
}

func (s *batchAuthCacheInvalidatorSpy) InvalidateAuthCacheByKey(context.Context, string)       {}
func (s *batchAuthCacheInvalidatorSpy) InvalidateAuthCacheByUserID(context.Context, int64)     {}
func (s *batchAuthCacheInvalidatorSpy) InvalidateAuthCacheByGroupID(_ context.Context, id int64) {
	s.invalidatedGroupIDs = append(s.invalidatedGroupIDs, id)
}

func TestAdminService_AddAndRemoveAccountsToGroup(t *testing.T) {
	gOpenAI := &Group{ID: 1, Name: "OpenAI Main", Platform: PlatformOpenAI, Status: StatusActive}
	gOAuthOnly := &Group{ID: 2, Name: "OpenAI OAuth", Platform: PlatformOpenAI, Status: StatusActive, RequireOAuthOnly: true}
	gComposite := &Group{ID: 3, Name: "Composite", Platform: PlatformComposite, Status: StatusActive}

	accOpenAIOAuth := &Account{ID: 10, Name: "oa-oauth", Platform: PlatformOpenAI, Type: AccountTypeOAuth}
	accOpenAIKey := &Account{ID: 11, Name: "oa-key", Platform: PlatformOpenAI, Type: AccountTypeAPIKey}
	accClaude := &Account{ID: 12, Name: "claude-1", Platform: PlatformAnthropic, Type: AccountTypeOAuth}
	accGateway := &Account{ID: 13, Name: "gw-1", Platform: PlatformGateway, Type: AccountTypeGateway}

	groupRepo := newBatchGroupRepoMem(gOpenAI, gOAuthOnly, gComposite)
	accRepo := newBatchAccountRepoMem(accOpenAIOAuth, accOpenAIKey, accClaude, accGateway)
	svc := &adminServiceImpl{groupRepo: groupRepo, accountRepo: accRepo}

	// Add compatible accounts (including gateway) to OpenAI group.
	res, err := svc.AddAccountsToGroup(context.Background(), gOpenAI.ID, []int64{10, 11, 13, 10})
	require.NoError(t, err)
	require.Equal(t, int64(3), res.AffectedCount)
	require.Equal(t, int64(3), res.AccountCount)

	// Platform mismatch rejected.
	_, err = svc.AddAccountsToGroup(context.Background(), gOpenAI.ID, []int64{12})
	require.Error(t, err)
	require.Contains(t, err.Error(), "platform")

	// OAuth-only group rejects API key account and gateway account.
	_, err = svc.AddAccountsToGroup(context.Background(), gOAuthOnly.ID, []int64{11})
	require.Error(t, err)
	require.Contains(t, err.Error(), "OAuth-only")

	_, err = svc.AddAccountsToGroup(context.Background(), gOAuthOnly.ID, []int64{13})
	require.Error(t, err)

	// Composite group accepts multiple concrete platforms.
	res, err = svc.AddAccountsToGroup(context.Background(), gComposite.ID, []int64{10, 12})
	require.NoError(t, err)
	require.Equal(t, int64(2), res.AccountCount)

	// Remove single/multiple accounts without touching remaining ones.
	remRes, err := svc.RemoveAccountsFromGroup(context.Background(), gOpenAI.ID, []int64{11, 13})
	require.NoError(t, err)
	require.Equal(t, int64(2), remRes.AffectedCount)
	require.Equal(t, int64(1), remRes.AccountCount)
	_, stillBound := groupRepo.bindings[gOpenAI.ID][10]
	require.True(t, stillBound)
}

func TestAdminService_CreateGroup_BindsExplicitAccountIDs(t *testing.T) {
	acc1 := &Account{ID: 21, Name: "oa-1", Platform: PlatformOpenAI, Type: AccountTypeOAuth}
	acc2 := &Account{ID: 22, Name: "claude-1", Platform: PlatformAnthropic, Type: AccountTypeOAuth}

	groupRepo := newBatchGroupRepoMem()
	accRepo := newBatchAccountRepoMem(acc1, acc2)
	svc := &adminServiceImpl{groupRepo: groupRepo, accountRepo: accRepo}

	// Rejects mismatched platform before creating group.
	_, err := svc.CreateGroup(context.Background(), &CreateGroupInput{
		Name:           "bad-group",
		Platform:       PlatformOpenAI,
		RateMultiplier: 1,
		AccountIDs:     []int64{22},
	})
	require.Error(t, err)
	require.Empty(t, groupRepo.groups)

	// Succeeds with compatible account.
	created, err := svc.CreateGroup(context.Background(), &CreateGroupInput{
		Name:           "good-group",
		Platform:       PlatformOpenAI,
		RateMultiplier: 1,
		AccountIDs:     []int64{21, 21},
	})
	require.NoError(t, err)
	require.Equal(t, int64(1), created.AccountCount)
	_, bound := groupRepo.bindings[created.ID][21]
	require.True(t, bound)
}

func TestAdminService_BulkUpdateGroups_ModelAllowlistModesAndAccounts(t *testing.T) {
	g1 := &Group{
		ID: 1, Name: "OpenAI A", Platform: PlatformOpenAI, Status: StatusActive,
		ModelAllowlist: GroupModelAllowlist{Enabled: true, Models: []string{"gpt-5.4", "gpt-5.4-mini"}},
	}
	g2 := &Group{
		ID: 2, Name: "OpenAI B", Platform: PlatformOpenAI, Status: StatusActive,
		ModelAllowlist: GroupModelAllowlist{Enabled: false, Models: []string{"old-model"}},
	}
	g3 := &Group{
		ID: 3, Name: "Claude A", Platform: PlatformAnthropic, Status: StatusActive,
		ModelAllowlist: GroupModelAllowlist{Enabled: true, Models: []string{"claude-opus-4-6"}},
	}

	accOA := &Account{ID: 101, Name: "oa-1", Platform: PlatformOpenAI, Type: AccountTypeOAuth}
	groupRepo := newBatchGroupRepoMem(g1, g2, g3)
	accRepo := newBatchAccountRepoMem(accOA)
	cacheSpy := &batchAuthCacheInvalidatorSpy{}
	svc := &adminServiceImpl{
		groupRepo:            groupRepo,
		accountRepo:          accRepo,
		authCacheInvalidator: cacheSpy,
	}

	// 1. Mode: add (appends to enabled allowlist; enables disabled allowlist with new models)
	res, err := svc.BulkUpdateGroups(context.Background(), &BulkUpdateGroupsInput{
		GroupIDs: []int64{1, 2},
		ModelAllowlist: &BulkGroupModelAllowlistInput{
			Mode:   BulkGroupModelAllowlistModeAdd,
			Models: []string{"GPT-5.4", "gpt-*-codex"},
		},
		AddAccountIDs: []int64{101},
	})
	require.NoError(t, err)
	require.Equal(t, 2, res.Success)
	require.Equal(t, 0, res.Failed)
	require.Equal(t, []string{"gpt-5.4", "gpt-5.4-mini", "gpt-*-codex"}, groupRepo.groups[1].ModelAllowlist.Models)
	require.True(t, groupRepo.groups[2].ModelAllowlist.Enabled)
	require.Equal(t, []string{"GPT-5.4", "gpt-*-codex"}, groupRepo.groups[2].ModelAllowlist.Models)
	require.Equal(t, []int64{1, 2}, cacheSpy.invalidatedGroupIDs)
	_, g1Has101 := groupRepo.bindings[1][101]
	_, g2Has101 := groupRepo.bindings[2][101]
	require.True(t, g1Has101)
	require.True(t, g2Has101)

	// 2. Mode: remove — removes matching model; fails group that would become empty without mutating it.
	res, err = svc.BulkUpdateGroups(context.Background(), &BulkUpdateGroupsInput{
		GroupIDs: []int64{1, 3},
		ModelAllowlist: &BulkGroupModelAllowlistInput{
			Mode:   BulkGroupModelAllowlistModeRemove,
			Models: []string{"gpt-5.4-mini", "claude-opus-4-6"},
		},
	})
	require.NoError(t, err)
	require.Equal(t, 1, res.Success)
	require.Equal(t, 1, res.Failed)
	require.Equal(t, []int64{1}, res.SuccessIDs)
	require.Equal(t, []int64{3}, res.FailedIDs)
	require.Equal(t, []string{"gpt-5.4", "gpt-*-codex"}, groupRepo.groups[1].ModelAllowlist.Models)
	require.Equal(t, []string{"claude-opus-4-6"}, groupRepo.groups[3].ModelAllowlist.Models)

	// 3. Mode: replace + account compatibility partial failure (g3 is anthropic, accOA is openai)
	res, err = svc.BulkUpdateGroups(context.Background(), &BulkUpdateGroupsInput{
		GroupIDs: []int64{2, 3},
		ModelAllowlist: &BulkGroupModelAllowlistInput{
			Mode:   BulkGroupModelAllowlistModeReplace,
			Models: []string{"gpt-6"},
		},
		AddAccountIDs: []int64{101},
	})
	require.NoError(t, err)
	require.Equal(t, 1, res.Success)
	require.Equal(t, 1, res.Failed)
	require.Equal(t, []string{"gpt-6"}, groupRepo.groups[2].ModelAllowlist.Models)
	// g3 failed pre-validation so its allowlist must NOT have been mutated!
	require.Equal(t, []string{"claude-opus-4-6"}, groupRepo.groups[3].ModelAllowlist.Models)

	// 4. Mode: disable + remove accounts
	res, err = svc.BulkUpdateGroups(context.Background(), &BulkUpdateGroupsInput{
		GroupIDs:         []int64{1, 2},
		ModelAllowlist:   &BulkGroupModelAllowlistInput{Mode: BulkGroupModelAllowlistModeDisable},
		RemoveAccountIDs: []int64{101},
	})
	require.NoError(t, err)
	require.Equal(t, 2, res.Success)
	require.False(t, groupRepo.groups[1].ModelAllowlist.Enabled)
	require.False(t, groupRepo.groups[2].ModelAllowlist.Enabled)
	require.Equal(t, []string{"gpt-5.4", "gpt-*-codex"}, groupRepo.groups[1].ModelAllowlist.Models)
	_, g1Has101 = groupRepo.bindings[1][101]
	require.False(t, g1Has101)

	// 5. Rejects simple mode
	svcSimple := &adminServiceImpl{cfg: &config.Config{RunMode: config.RunModeSimple}}
	_, err = svcSimple.BulkUpdateGroups(context.Background(), &BulkUpdateGroupsInput{
		GroupIDs:       []int64{1},
		ModelAllowlist: &BulkGroupModelAllowlistInput{Mode: BulkGroupModelAllowlistModeDisable},
	})
	require.Error(t, err)
}

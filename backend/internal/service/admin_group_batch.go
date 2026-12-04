package service

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/config"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

const (
	BulkGroupModelAllowlistModeReplace = "replace"
	BulkGroupModelAllowlistModeAdd     = "add"
	BulkGroupModelAllowlistModeRemove  = "remove"
	BulkGroupModelAllowlistModeDisable = "disable"

	maxBulkUpdateGroups    = 200
	maxBulkGroupAccountIDs = 500
)

type groupAccountUnbinder interface {
	UnbindAccountsFromGroup(ctx context.Context, groupID int64, accountIDs []int64) (int64, error)
}

type groupAccountBinderWithCount interface {
	BindAccountsToGroupWithCount(ctx context.Context, groupID int64, accountIDs []int64) (int64, error)
}

type groupBulkMutator interface {
	ApplyBulkGroupMutation(ctx context.Context, groupID int64, allowlist *GroupModelAllowlist, addAccountIDs, removeAccountIDs []int64) error
}

// GroupAccountMutationResult 描述单分组添加或移除账号后的结果统计。
type GroupAccountMutationResult struct {
	GroupID            int64 `json:"group_id"`
	AffectedCount      int64 `json:"affected_count"`
	AccountCount       int64 `json:"account_count"`
	ActiveAccountCount int64 `json:"active_account_count"`
}

// BulkGroupModelAllowlistInput 描述批量更新分组模型白名单的策略与条目。
type BulkGroupModelAllowlistInput struct {
	Mode   string   `json:"mode"`
	Models []string `json:"models,omitempty"`
}

// BulkUpdateGroupsInput 描述批量管理分组的输入（模型白名单 + 账号增删）。
type BulkUpdateGroupsInput struct {
	GroupIDs         []int64                       `json:"group_ids"`
	ModelAllowlist   *BulkGroupModelAllowlistInput `json:"model_allowlist,omitempty"`
	AddAccountIDs    []int64                       `json:"add_account_ids,omitempty"`
	RemoveAccountIDs []int64                       `json:"remove_account_ids,omitempty"`
}

// BulkUpdateGroupResultItem 记录批量操作中单个分组的处理结果。
type BulkUpdateGroupResultItem struct {
	GroupID   int64  `json:"group_id"`
	GroupName string `json:"group_name,omitempty"`
	Success   bool   `json:"success"`
	Error     string `json:"error,omitempty"`
}

// BulkUpdateGroupsResult 汇总批量管理分组的执行结果。
type BulkUpdateGroupsResult struct {
	Success    int                         `json:"success"`
	Failed     int                         `json:"failed"`
	SuccessIDs []int64                     `json:"success_ids"`
	FailedIDs  []int64                     `json:"failed_ids"`
	Results    []BulkUpdateGroupResultItem `json:"results"`
}

func uniquePositiveGroupInt64s(ids []int64) []int64 {
	if len(ids) == 0 {
		return nil
	}
	seen := make(map[int64]struct{}, len(ids))
	out := make([]int64, 0, len(ids))
	for _, id := range ids {
		if id <= 0 {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	return out
}

func mergeUniquePositiveGroupInt64s(lists ...[]int64) []int64 {
	seen := make(map[int64]struct{})
	var out []int64
	for _, list := range lists {
		for _, id := range list {
			if id <= 0 {
				continue
			}
			if _, ok := seen[id]; ok {
				continue
			}
			seen[id] = struct{}{}
			out = append(out, id)
		}
	}
	return out
}

func validateAccountsForGroupBinding(group *Group, requestedIDs []int64, accounts []*Account) error {
	if group == nil {
		return ErrGroupNotFound
	}
	byID := make(map[int64]*Account, len(accounts))
	for _, acc := range accounts {
		if acc != nil {
			byID[acc.ID] = acc
		}
	}
	for _, id := range requestedIDs {
		acc, ok := byID[id]
		if !ok {
			return infraerrors.BadRequest("ACCOUNT_NOT_FOUND", fmt.Sprintf("account #%d not found", id))
		}
		if acc.IsGateway() || acc.Platform == PlatformGateway {
			if err := ValidateGatewayAccountGroup(acc, group); err != nil {
				return infraerrors.BadRequest("GROUP_ACCOUNT_PLATFORM_MISMATCH", fmt.Sprintf("gateway account %q (#%d) cannot be bound to group %q: %v", acc.Name, acc.ID, group.Name, err))
			}
			continue
		}
		if group.Platform == PlatformComposite {
			if !isConcreteRequestPlatform(acc.Platform) {
				return infraerrors.BadRequest("GROUP_ACCOUNT_PLATFORM_MISMATCH", fmt.Sprintf("account %q (#%d) platform %q is not supported in composite group %q", acc.Name, acc.ID, acc.Platform, group.Name))
			}
		} else if acc.Platform != group.Platform {
			return infraerrors.BadRequest("GROUP_ACCOUNT_PLATFORM_MISMATCH", fmt.Sprintf("account %q (#%d) platform %q does not match group %q platform %q", acc.Name, acc.ID, acc.Platform, group.Name, group.Platform))
		}
		if group.RequireOAuthOnly && groupSupportsOAuthOnlyFilter(group.Platform) && acc.Type == AccountTypeAPIKey {
			return infraerrors.BadRequest("GROUP_REQUIRES_OAUTH_ONLY", fmt.Sprintf("account %q (#%d) is an API key account, but group %q requires OAuth-only accounts", acc.Name, acc.ID, group.Name))
		}
	}
	return nil
}

func validateBulkModelAllowlistInput(input *BulkGroupModelAllowlistInput) (string, []string, error) {
	if input == nil {
		return "", nil, nil
	}
	mode := strings.ToLower(strings.TrimSpace(input.Mode))
	switch mode {
	case BulkGroupModelAllowlistModeReplace, BulkGroupModelAllowlistModeAdd, BulkGroupModelAllowlistModeRemove:
		normalized, err := normalizeGroupModelAllowlist(GroupModelAllowlist{
			Enabled: true,
			Models:  input.Models,
		})
		if err != nil {
			return "", nil, err
		}
		return mode, normalized.Models, nil
	case BulkGroupModelAllowlistModeDisable:
		return mode, nil, nil
	default:
		return "", nil, infraerrors.BadRequest(
			"INVALID_BULK_MODEL_ALLOWLIST_MODE",
			fmt.Sprintf("unsupported model allowlist bulk mode %q; expected replace, add, remove, or disable", input.Mode),
		)
	}
}

func applyBulkModelAllowlist(current GroupModelAllowlist, mode string, models []string) (GroupModelAllowlist, bool, error) {
	switch mode {
	case BulkGroupModelAllowlistModeReplace:
		next, err := normalizeGroupModelAllowlist(GroupModelAllowlist{
			Enabled: true,
			Models:  models,
		})
		if err != nil {
			return current, false, err
		}
		if current.Enabled == next.Enabled && slices.Equal(current.Models, next.Models) {
			return current, false, nil
		}
		return next, true, nil

	case BulkGroupModelAllowlistModeAdd:
		combined := make([]string, 0, len(current.Models)+len(models))
		if current.Enabled {
			combined = append(combined, current.Models...)
		}
		combined = append(combined, models...)
		next, err := normalizeGroupModelAllowlist(GroupModelAllowlist{
			Enabled: true,
			Models:  combined,
		})
		if err != nil {
			return current, false, err
		}
		if current.Enabled == next.Enabled && slices.Equal(current.Models, next.Models) {
			return current, false, nil
		}
		return next, true, nil

	case BulkGroupModelAllowlistModeRemove:
		if !current.Enabled {
			// 未启用白名单的分组原本允许全部模型，移除白名单项无需变更。
			return current, false, nil
		}
		removeSet := make(map[string]struct{}, len(models))
		for _, m := range models {
			removeSet[strings.ToLower(strings.TrimSpace(m))] = struct{}{}
		}
		remaining := make([]string, 0, len(current.Models))
		changed := false
		for _, existing := range current.Models {
			key := strings.ToLower(strings.TrimSpace(existing))
			if _, drop := removeSet[key]; drop {
				changed = true
				continue
			}
			remaining = append(remaining, existing)
		}
		if len(remaining) == 0 {
			return current, false, infraerrors.New(
				http.StatusBadRequest,
				"INVALID_MODEL_ALLOWLIST",
				"removing these models would leave the allowlist empty; disable the allowlist instead",
			)
		}
		if !changed {
			return current, false, nil
		}
		next, err := normalizeGroupModelAllowlist(GroupModelAllowlist{
			Enabled: true,
			Models:  remaining,
		})
		if err != nil {
			return current, false, err
		}
		return next, true, nil

	case BulkGroupModelAllowlistModeDisable:
		if !current.Enabled {
			return current, false, nil
		}
		preserved := append([]string(nil), current.Models...)
		return GroupModelAllowlist{
			Enabled: false,
			Models:  preserved,
		}, true, nil

	default:
		return current, false, infraerrors.BadRequest("INVALID_BULK_MODEL_ALLOWLIST_MODE", "unsupported model allowlist bulk mode")
	}
}

// AddAccountsToGroup 将一个或多个账号便捷绑定到指定分组（幂等，不影响其他已有账号绑定与配置）。
func (s *adminServiceImpl) AddAccountsToGroup(ctx context.Context, groupID int64, accountIDs []int64) (*GroupAccountMutationResult, error) {
	if groupID <= 0 {
		return nil, infraerrors.BadRequest("INVALID_GROUP_ID", "invalid group id")
	}
	ids := uniquePositiveGroupInt64s(accountIDs)
	if len(ids) == 0 {
		return nil, infraerrors.BadRequest("ACCOUNT_IDS_REQUIRED", "account_ids must contain at least one positive account id")
	}
	if len(ids) > maxBulkGroupAccountIDs {
		return nil, infraerrors.BadRequest("TOO_MANY_ACCOUNTS", fmt.Sprintf("at most %d accounts can be updated at once", maxBulkGroupAccountIDs))
	}
	if s.accountRepo == nil {
		return nil, infraerrors.ServiceUnavailable("ACCOUNT_REPOSITORY_UNAVAILABLE", "account repository is not configured")
	}

	group, err := s.groupRepo.GetByID(ctx, groupID)
	if err != nil {
		return nil, err
	}
	if err := s.validateSimpleModeGroupAccess(group); err != nil {
		return nil, err
	}

	accounts, err := s.accountRepo.GetByIDs(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch accounts: %w", err)
	}
	if err := validateAccountsForGroupBinding(group, ids, accounts); err != nil {
		return nil, err
	}

	affected := int64(len(ids))
	if binder, ok := s.groupRepo.(groupAccountBinderWithCount); ok {
		affected, err = binder.BindAccountsToGroupWithCount(ctx, groupID, ids)
		if err != nil {
			return nil, fmt.Errorf("failed to bind accounts to group: %w", err)
		}
	} else if err := s.groupRepo.BindAccountsToGroup(ctx, groupID, ids); err != nil {
		return nil, fmt.Errorf("failed to bind accounts to group: %w", err)
	}

	total, active, countErr := s.groupRepo.GetAccountCount(ctx, groupID)
	if countErr != nil {
		total = group.AccountCount
		active = group.ActiveAccountCount
	}
	return &GroupAccountMutationResult{
		GroupID:            groupID,
		AffectedCount:      affected,
		AccountCount:       total,
		ActiveAccountCount: active,
	}, nil
}

// RemoveAccountsFromGroup 从指定分组批量解绑一个或多个账号。
func (s *adminServiceImpl) RemoveAccountsFromGroup(ctx context.Context, groupID int64, accountIDs []int64) (*GroupAccountMutationResult, error) {
	if groupID <= 0 {
		return nil, infraerrors.BadRequest("INVALID_GROUP_ID", "invalid group id")
	}
	ids := uniquePositiveGroupInt64s(accountIDs)
	if len(ids) == 0 {
		return nil, infraerrors.BadRequest("ACCOUNT_IDS_REQUIRED", "account_ids must contain at least one positive account id")
	}
	if len(ids) > maxBulkGroupAccountIDs {
		return nil, infraerrors.BadRequest("TOO_MANY_ACCOUNTS", fmt.Sprintf("at most %d accounts can be updated at once", maxBulkGroupAccountIDs))
	}

	group, err := s.groupRepo.GetByID(ctx, groupID)
	if err != nil {
		return nil, err
	}
	if err := s.validateSimpleModeGroupAccess(group); err != nil {
		return nil, err
	}

	unbinder, ok := s.groupRepo.(groupAccountUnbinder)
	if !ok {
		return nil, infraerrors.ServiceUnavailable("GROUP_ACCOUNT_UNBIND_UNAVAILABLE", "group account unbinding is not supported by the configured repository")
	}
	affected, err := unbinder.UnbindAccountsFromGroup(ctx, groupID, ids)
	if err != nil {
		return nil, fmt.Errorf("failed to unbind accounts from group: %w", err)
	}

	total, active, countErr := s.groupRepo.GetAccountCount(ctx, groupID)
	if countErr != nil {
		total = group.AccountCount
		active = group.ActiveAccountCount
	}
	return &GroupAccountMutationResult{
		GroupID:            groupID,
		AffectedCount:      affected,
		AccountCount:       total,
		ActiveAccountCount: active,
	}, nil
}

// BulkUpdateGroups 批量调整多个分组的模型白名单与账号绑定。
func (s *adminServiceImpl) BulkUpdateGroups(ctx context.Context, input *BulkUpdateGroupsInput) (*BulkUpdateGroupsResult, error) {
	if s.cfg != nil && s.cfg.RunMode == config.RunModeSimple {
		return nil, infraerrors.BadRequest("SIMPLE_MODE_UNSUPPORTED", "bulk group updates are not supported in simple mode")
	}
	if input == nil {
		return nil, infraerrors.BadRequest("INVALID_REQUEST", "request body is required")
	}

	groupIDs := uniquePositiveGroupInt64s(input.GroupIDs)
	if len(groupIDs) == 0 {
		return nil, infraerrors.BadRequest("GROUP_IDS_REQUIRED", "group_ids must contain at least one positive group id")
	}
	if len(groupIDs) > maxBulkUpdateGroups {
		return nil, infraerrors.BadRequest("TOO_MANY_GROUPS", fmt.Sprintf("at most %d groups can be updated at once", maxBulkUpdateGroups))
	}

	addAccountIDs := uniquePositiveGroupInt64s(input.AddAccountIDs)
	removeAccountIDs := uniquePositiveGroupInt64s(input.RemoveAccountIDs)
	if len(addAccountIDs) > maxBulkGroupAccountIDs || len(removeAccountIDs) > maxBulkGroupAccountIDs {
		return nil, infraerrors.BadRequest("TOO_MANY_ACCOUNTS", fmt.Sprintf("at most %d accounts can be added or removed at once", maxBulkGroupAccountIDs))
	}
	if len(addAccountIDs) > 0 && len(removeAccountIDs) > 0 {
		removeSet := make(map[int64]struct{}, len(removeAccountIDs))
		for _, id := range removeAccountIDs {
			removeSet[id] = struct{}{}
		}
		for _, id := range addAccountIDs {
			if _, conflict := removeSet[id]; conflict {
				return nil, infraerrors.BadRequest("OVERLAPPING_ACCOUNT_IDS", fmt.Sprintf("account #%d cannot be both added and removed in the same bulk update", id))
			}
		}
	}
	if input.ModelAllowlist == nil && len(addAccountIDs) == 0 && len(removeAccountIDs) == 0 {
		return nil, infraerrors.BadRequest("EMPTY_BULK_UPDATE", "at least one update operation (model_allowlist, add_account_ids, or remove_account_ids) is required")
	}

	allowlistMode, allowlistModels, err := validateBulkModelAllowlistInput(input.ModelAllowlist)
	if err != nil {
		return nil, err
	}

	var addAccounts []*Account
	if len(addAccountIDs) > 0 {
		if s.accountRepo == nil {
			return nil, infraerrors.ServiceUnavailable("ACCOUNT_REPOSITORY_UNAVAILABLE", "account repository is not configured")
		}
		addAccounts, err = s.accountRepo.GetByIDs(ctx, addAccountIDs)
		if err != nil {
			return nil, fmt.Errorf("failed to fetch accounts to add: %w", err)
		}
		found := make(map[int64]struct{}, len(addAccounts))
		for _, acc := range addAccounts {
			if acc != nil {
				found[acc.ID] = struct{}{}
			}
		}
		for _, id := range addAccountIDs {
			if _, ok := found[id]; !ok {
				return nil, infraerrors.BadRequest("ACCOUNT_NOT_FOUND", fmt.Sprintf("account #%d not found", id))
			}
		}
	}

	var unbinder groupAccountUnbinder
	if len(removeAccountIDs) > 0 {
		var ok bool
		unbinder, ok = s.groupRepo.(groupAccountUnbinder)
		if !ok {
			return nil, infraerrors.ServiceUnavailable("GROUP_ACCOUNT_UNBIND_UNAVAILABLE", "group account unbinding is not supported by the configured repository")
		}
	}

	result := &BulkUpdateGroupsResult{
		SuccessIDs: make([]int64, 0, len(groupIDs)),
		FailedIDs:  make([]int64, 0),
		Results:    make([]BulkUpdateGroupResultItem, 0, len(groupIDs)),
	}

	recordFail := func(groupID int64, groupName string, cause error) {
		result.Failed++
		result.FailedIDs = append(result.FailedIDs, groupID)
		result.Results = append(result.Results, BulkUpdateGroupResultItem{
			GroupID:   groupID,
			GroupName: groupName,
			Success:   false,
			Error:     cause.Error(),
		})
	}

	for _, groupID := range groupIDs {
		group, getErr := s.groupRepo.GetByID(ctx, groupID)
		if getErr != nil {
			recordFail(groupID, "", getErr)
			continue
		}

		// 针对单个分组先做完整校验，再执行写入，避免半成功状态。
		var nextAllowlist GroupModelAllowlist
		var allowlistChanged bool
		if input.ModelAllowlist != nil {
			var applyErr error
			nextAllowlist, allowlistChanged, applyErr = applyBulkModelAllowlist(group.ModelAllowlist, allowlistMode, allowlistModels)
			if applyErr != nil {
				recordFail(groupID, group.Name, applyErr)
				continue
			}
		}
		if len(addAccountIDs) > 0 {
			if bindErr := validateAccountsForGroupBinding(group, addAccountIDs, addAccounts); bindErr != nil {
				recordFail(groupID, group.Name, bindErr)
				continue
			}
		}

		if mutator, ok := s.groupRepo.(groupBulkMutator); ok {
			var allowlistPtr *GroupModelAllowlist
			if allowlistChanged {
				allowlistPtr = &nextAllowlist
			}
			if mutErr := mutator.ApplyBulkGroupMutation(ctx, groupID, allowlistPtr, addAccountIDs, removeAccountIDs); mutErr != nil {
				recordFail(groupID, group.Name, mutErr)
				continue
			}
			if allowlistChanged && s.authCacheInvalidator != nil {
				s.authCacheInvalidator.InvalidateAuthCacheByGroupID(ctx, groupID)
			}
		} else {
			if allowlistChanged {
				group.ModelAllowlist = nextAllowlist
				if updateErr := s.groupRepo.Update(ctx, group); updateErr != nil {
					recordFail(groupID, group.Name, updateErr)
					continue
				}
				if s.authCacheInvalidator != nil {
					s.authCacheInvalidator.InvalidateAuthCacheByGroupID(ctx, groupID)
				}
			}

			if len(addAccountIDs) > 0 {
				if bindErr := s.groupRepo.BindAccountsToGroup(ctx, groupID, addAccountIDs); bindErr != nil {
					recordFail(groupID, group.Name, bindErr)
					continue
				}
			}

			if len(removeAccountIDs) > 0 {
				if _, unbindErr := unbinder.UnbindAccountsFromGroup(ctx, groupID, removeAccountIDs); unbindErr != nil {
					recordFail(groupID, group.Name, unbindErr)
					continue
				}
			}
		}

		result.Success++
		result.SuccessIDs = append(result.SuccessIDs, groupID)
		result.Results = append(result.Results, BulkUpdateGroupResultItem{
			GroupID:   groupID,
			GroupName: group.Name,
			Success:   true,
		})
	}

	return result, nil
}

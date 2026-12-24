package group

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	v1 "github.com/wingfeng/idxadmin/api/group/v1"
	"github.com/wingfeng/idxadmin/internal/dao"
	"github.com/wingfeng/idxadmin/internal/logic/common"
	"github.com/wingfeng/idxadmin/internal/model"
	"github.com/wingfeng/idxadmin/internal/model/do"
	"github.com/wingfeng/idxadmin/internal/model/entity"
	"github.com/wingfeng/idxadmin/service"
)

type sGroup struct {
	crud service.ICRUD[entity.Groups]
}

func init() {
	service.RegisterGroup(New())
}
func New() service.IGroup {
	return &sGroup{crud: common.NewCRUD[entity.Groups]()}
}
func (s *sGroup) Get(ctx context.Context, id int64) (*entity.Groups, error) {
	r, err := s.crud.Get(ctx, id)
	return &r, err
}
func (s *sGroup) Delete(ctx context.Context, id int64) error {
	// 删除组会移除用户的组关联，先取出受影响的用户用于清理缓存。
	memberIds, err := s.memberIds(ctx, id)
	if err != nil {
		return err
	}
	err = dao.UserGroups.DB().Transaction(context.TODO(), func(ctx context.Context, tx gdb.TX) error {
		_, err := tx.Ctx(ctx).Model(&entity.UserGroups{}).Delete("group_id=?", id)
		if err != nil {
			return err
		}
		_, err = tx.Ctx(ctx).Model(&entity.Groups{}).Delete("id=?", id)
		return err
	})
	if err != nil {
		return err
	}
	s.removeUserCache(ctx, "Group Delete", memberIds)
	return nil
}
func (s *sGroup) List(ctx context.Context, req *v1.ListReq) (*model.PageRes, error) {
	return s.crud.List(ctx, &req.PageReq)

}
func (s *sGroup) Save(ctx context.Context, req *v1.SaveReq) error {
	return s.crud.Save(ctx, req.Groups)
}
func (s *sGroup) AddMember(ctx context.Context, req *v1.AddMemberReq) error {
	items := make([]*do.UserGroups, 0)
	for _, v := range req.UserIds {
		ur := &do.UserGroups{UserId: v, GroupId: req.Id}
		items = append(items, ur)
	}
	_, err := dao.UserGroups.Ctx(ctx).OnConflict("group_id", "user_id").Save(items)
	if err != nil {
		return err
	}
	s.removeUserCache(ctx, "Group Add Member", req.UserIds)
	return nil
}
func (s *sGroup) Members(ctx context.Context, req *v1.MembersReq) (*model.PageRes, error) {
	items := make([]entity.Users, 0)
	count := 0
	tx := dao.Users.Ctx(ctx).InnerJoin("user_groups", "user_groups.user_id=users.id").Where("user_groups.group_id=?", req.Id)

	err := tx.Handler(common.Paginate(&req.PageReq)).ScanAndCount(&items, &count, false)
	res := &model.PageRes{}
	res.PageSize = req.PageSize
	res.Page = req.Page
	res.Total = count
	res.List = items
	return res, err
}
func (s *sGroup) RemoveMember(ctx context.Context, req *v1.RemoveMemberReq) error {
	_, err := dao.UserGroups.Ctx(ctx).Delete("group_id=? and user_id in (?)", req.Id, req.UserIds)
	if err != nil {
		return err
	}
	s.removeUserCache(ctx, "Group Remove Member", req.UserIds)
	return nil
}

// memberIds 返回组下的用户 ID。
func (s *sGroup) memberIds(ctx context.Context, groupId int64) ([]int64, error) {
	items := make([]entity.UserGroups, 0)
	err := dao.UserGroups.Ctx(ctx).Where("group_id=?", groupId).Scan(&items)
	if err != nil {
		return nil, err
	}
	ids := make([]int64, 0, len(items))
	for _, item := range items {
		ids = append(ids, int64(item.UserId))
	}
	return ids, nil
}

// removeUserCache 清理组成员变更后的用户缓存，失败只记日志，不影响业务结果。
func (s *sGroup) removeUserCache(ctx context.Context, op string, userIds []int64) {
	if err := common.RemoveUserCacheByIDs(ctx, userIds); err != nil {
		g.Log().Error(ctx, op, "userIds", userIds, "remove cache", err)
	}
}

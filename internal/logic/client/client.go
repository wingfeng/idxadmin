package client

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/gconv"
	"github.com/wingfeng/idx-oauth2/utils"
	v1 "github.com/wingfeng/idxadmin/api/client/v1"
	"github.com/wingfeng/idxadmin/internal/consts"
	"github.com/wingfeng/idxadmin/internal/dao"
	"github.com/wingfeng/idxadmin/internal/logic/common"
	"github.com/wingfeng/idxadmin/internal/model/do"
	"github.com/wingfeng/idxadmin/internal/model/entity"
	"github.com/wingfeng/idxadmin/service"
)

type (
	sClient struct{}
)

func init() {
	service.RegisterClient(New())
}
func New() service.IClient {

	return &sClient{}
}

// Get one client by id.
func (s *sClient) Get(ctx context.Context, id int) (*entity.Clients, error) {

	if row, err := dao.Clients.Ctx(ctx).One("id=?", id); err != nil {
		return nil, err
	} else {
		result := &entity.Clients{}
		err = row.Struct(result)
		return result, err
	}

}
func (s *sClient) List(ctx context.Context, req *v1.ListReq) (*v1.ListRes, error) {

	items := make([]entity.Clients, 0)
	count := 0
	err := dao.Clients.Ctx(ctx).Handler(common.Paginate(&req.PageReq)).ScanAndCount(&items, &count, true)
	res := &v1.ListRes{}
	res.PageSize = req.PageSize
	res.Page = req.Page
	res.Total = count
	res.List = items
	return res, err
}
func (s *sClient) Save(ctx context.Context, req *v1.SaveReq) (err error) {
	var result sql.Result
	sub := ctx.Value(consts.SUBJECT_KEY)
	account := ctx.Value(consts.ACCOUNT_KEY)
	// client_id 可能被改名，先取出旧值，保存后新旧缓存键都要清理。
	oldClientId := s.clientIdById(ctx, req.Clients.Id)
	if req.Clients.Id == 0 {
		newObj := &do.Clients{}
		gconv.Struct(req.Clients, newObj)
		newObj.Creator = account
		newObj.CreatorId = sub
		newObj.Id = nil
		result, err = dao.Clients.Ctx(ctx).Insert(newObj)
	} else {
		req.UpdatorId = sub.(string)
		req.Updator = account.(string)
		result, err = dao.Clients.Ctx(ctx).OnConflict("id").Save(req.Clients)
	}
	g.Log().Info(ctx, "sql result:", "result:", result)
	// if ra, er := result.RowsAffected(); ra == 0 || er != nil {
	// 	return fmt.Errorf("save error ,no rows affected %s", er)
	// }
	if err != nil {
		return err
	}
	s.removeClientCache(ctx, oldClientId, req.Clients.ClientId)
	return nil
}
func (s *sClient) Delete(ctx context.Context, req *v1.DeleteReq) (err error) {
	clientId := s.clientIdById(ctx, req.Id)
	if _, err = dao.Clients.Ctx(ctx).Delete("id=?", req.Id); err != nil {
		return err
	}
	s.removeClientCache(ctx, clientId)
	return nil
}
func (s *sClient) GenerateSecret(ctx context.Context, req *v1.GenerateSecretReq) (string, error) {
	count, err := dao.ClientSecrets.Ctx(ctx).Where("client_id=?", req.ClientId).Count()
	if err != nil {
		return "", err
	}
	if count > 2 {
		return "", fmt.Errorf("client %d already has 3 secrets, please delete some of them first", req.ClientId)
	}

	secret := utils.GenerateRandomString(32)
	newHash, _ := utils.HashPassword(secret)
	// newSecrets := &struct {
	// 	ClientId   int64       `json:"clientId" form:"clientId"`
	// 	Value      string      `json:"value" form:"value"`
	// 	Name       string      `json:"name" form:"name"`
	// 	Expiration *gtime.Time `json:"expiration" form:"expiration"`
	// }{
	// 	ClientId:   req.ClientId,
	// 	Value:      newHash,
	// 	Name:       req.Name,
	// 	Expiration: gtime.New(req.Expiration),
	// }
	newSecrets := &do.ClientSecrets{
		ClientId:   req.ClientId,
		Value:      newHash,
		Name:       req.Name,
		Expiration: gtime.New(req.Expiration),
	}
	_, err = dao.ClientSecrets.Ctx(ctx).Insert(newSecrets)
	if err != nil {
		return "", err
	}
	s.removeClientCache(ctx, s.clientIdById(ctx, req.ClientId))
	return secret, err
}

func (s *sClient) GetSecrets(ctx context.Context, req *v1.GetClientSecretsReq) ([]*entity.ClientSecrets, error) {
	items := make([]*entity.ClientSecrets, 0)
	err := dao.ClientSecrets.Ctx(ctx).Where("client_id=?", req.ClientId).Scan(&items)
	return items, err
}
func (s *sClient) DeleteSecret(ctx context.Context, req *v1.DeleteSecretReq) error {
	// 密钥属于客户端配置的一部分，删除后需按所属客户端清理缓存。
	v, err := dao.ClientSecrets.Ctx(ctx).Where("id=?", req.Id).Value(dao.ClientSecrets.Columns().ClientId)
	if err != nil {
		return err
	}
	if _, err = dao.ClientSecrets.Ctx(ctx).Delete("id=?", req.Id); err != nil {
		return err
	}
	if v != nil && !v.IsNil() {
		s.removeClientCache(ctx, s.clientIdById(ctx, v))
	}
	return nil
}
func (s *sClient) SetCORS(ctx context.Context, req *v1.SetCORSReq) error {
	_, err := dao.ClientCorsOrigins.Ctx(ctx).Delete("client_id=?", req.ClientId)
	for _, origin := range req.Origins {
		_, err := dao.ClientCorsOrigins.Ctx(ctx).Insert(do.ClientCorsOrigins{
			ClientId: req.ClientId,
			Origin:   origin,
		})
		if err != nil {
			return err
		}
	}
	s.removeClientCache(ctx, s.clientIdById(ctx, req.ClientId))
	return err
}

// clientIdById 按 clients.id 取 client_id，用于定位 idx 服务端的客户端缓存键。
func (s *sClient) clientIdById(ctx context.Context, id any) string {
	if gconv.Int64(id) <= 0 {
		return ""
	}
	v, err := dao.Clients.Ctx(ctx).Where("id=?", id).Value(dao.Clients.Columns().ClientId)
	if err != nil {
		g.Log().Error(ctx, "Client Load ClientId", "id", id, "error", err)
		return ""
	}
	if v == nil || v.IsNil() {
		return ""
	}
	return v.String()
}

// removeClientCache 清理 idx 服务端的客户端缓存，失败只记日志，不影响业务结果。
func (s *sClient) removeClientCache(ctx context.Context, clientIds ...string) {
	if err := common.RemoveClientCache(ctx, clientIds...); err != nil {
		g.Log().Error(ctx, "Client Remove Cache", "clientIds", clientIds, "error", err)
	}
}

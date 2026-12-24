package scope

import (
	"context"
	"testing"

	_ "github.com/gogf/gf/contrib/drivers/pgsql/v2"
	"github.com/gogf/gf/v2/test/gtest"
	"github.com/wingfeng/idxadmin/service"
)

func TestDelet(t *testing.T) {
	ctx := context.Background()
	s := service.Scope()
	err := s.Delete(ctx, 1)
	gtest.AssertNil(err)
}

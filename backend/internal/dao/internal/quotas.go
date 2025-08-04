// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// QuotasDao is the data access object for the table quotas.
type QuotasDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  QuotasColumns      // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// QuotasColumns defines and stores column names for the table quotas.
type QuotasColumns struct {
	Id             string //
	UserId         string //
	CpuTotalMilli  string // 1000 milli = 1 cpu
	CpuUsedMilli   string //
	MemoryTotalMb  string //
	MemoryUsedMb   string //
	StorageTotalGb string //
	StorageUsedGb  string //
	CreatedAt      string //
	UpdatedAt      string //
}

// quotasColumns holds the columns for the table quotas.
var quotasColumns = QuotasColumns{
	Id:             "id",
	UserId:         "user_id",
	CpuTotalMilli:  "cpu_total_milli",
	CpuUsedMilli:   "cpu_used_milli",
	MemoryTotalMb:  "memory_total_mb",
	MemoryUsedMb:   "memory_used_mb",
	StorageTotalGb: "storage_total_gb",
	StorageUsedGb:  "storage_used_gb",
	CreatedAt:      "created_at",
	UpdatedAt:      "updated_at",
}

// NewQuotasDao creates and returns a new DAO object for table data access.
func NewQuotasDao(handlers ...gdb.ModelHandler) *QuotasDao {
	return &QuotasDao{
		group:    "default",
		table:    "quotas",
		columns:  quotasColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *QuotasDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *QuotasDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *QuotasDao) Columns() QuotasColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *QuotasDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *QuotasDao) Ctx(ctx context.Context) *gdb.Model {
	model := dao.DB().Model(dao.table)
	for _, handler := range dao.handlers {
		model = handler(model)
	}
	return model.Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rolls back the transaction and returns the error if function f returns a non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note: Do not commit or roll back the transaction in function f,
// as it is automatically handled by this function.
func (dao *QuotasDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// PvcsDao is the data access object for the table pvcs.
type PvcsDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  PvcsColumns        // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// PvcsColumns defines and stores column names for the table pvcs.
type PvcsColumns struct {
	Id               string //
	UserId           string //
	PvcName          string // User-defined
	LimitGb          string //
	StorageClassName string //
	AccessMode       string //
	CreatedAt        string //
	UpdatedAt        string //
	Status           string // Pending, Bound, Lost
}

// pvcsColumns holds the columns for the table pvcs.
var pvcsColumns = PvcsColumns{
	Id:               "id",
	UserId:           "user_id",
	PvcName:          "pvc_name",
	LimitGb:          "limit_gb",
	StorageClassName: "storage_class_name",
	AccessMode:       "access_mode",
	CreatedAt:        "created_at",
	UpdatedAt:        "updated_at",
	Status:           "status",
}

// NewPvcsDao creates and returns a new DAO object for table data access.
func NewPvcsDao(handlers ...gdb.ModelHandler) *PvcsDao {
	return &PvcsDao{
		group:    "default",
		table:    "pvcs",
		columns:  pvcsColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *PvcsDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *PvcsDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *PvcsDao) Columns() PvcsColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *PvcsDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *PvcsDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *PvcsDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

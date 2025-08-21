// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// TemplatesDao is the data access object for the table templates.
type TemplatesDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  TemplatesColumns   // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// TemplatesColumns defines and stores column names for the table templates.
type TemplatesColumns struct {
	Id            string //
	Name          string //
	Version       string //
	Content       string //
	SchemaJson    string //
	DefaultValues string //
	DeletedAt     string //
	CreatedAt     string //
	UpdatedAt     string //
}

// templatesColumns holds the columns for the table templates.
var templatesColumns = TemplatesColumns{
	Id:            "id",
	Name:          "name",
	Version:       "version",
	Content:       "content",
	SchemaJson:    "schema_json",
	DefaultValues: "default_values",
	DeletedAt:     "deleted_at",
	CreatedAt:     "created_at",
	UpdatedAt:     "updated_at",
}

// NewTemplatesDao creates and returns a new DAO object for table data access.
func NewTemplatesDao(handlers ...gdb.ModelHandler) *TemplatesDao {
	return &TemplatesDao{
		group:    "default",
		table:    "templates",
		columns:  templatesColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *TemplatesDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *TemplatesDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *TemplatesDao) Columns() TemplatesColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *TemplatesDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *TemplatesDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *TemplatesDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

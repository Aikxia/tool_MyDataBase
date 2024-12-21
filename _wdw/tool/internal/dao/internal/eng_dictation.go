// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// EngDictationDao is the data access object for table dictation.
type EngDictationDao struct {
	table   string              // table is the underlying table name of the DAO.
	group   string              // group is the database configuration group name of current DAO.
	columns EngDictationColumns // columns contains all the column names of Table for convenient usage.
}

// EngDictationColumns defines and stores column names for table dictation.
type EngDictationColumns struct {
	StartTime string //
	Range     string // 听写范围
	Right     string //
	Err       string //
	Zql       string // 正确率
}

// engDictationColumns holds the columns for table dictation.
var engDictationColumns = EngDictationColumns{
	StartTime: "startTime",
	Range:     "range",
	Right:     "right",
	Err:       "err",
	Zql:       "zql",
}

// NewEngDictationDao creates and returns a new DAO object for table data access.
func NewEngDictationDao() *EngDictationDao {
	return &EngDictationDao{
		group:   "eng",
		table:   "dictation",
		columns: engDictationColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *EngDictationDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of current dao.
func (dao *EngDictationDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *EngDictationDao) Columns() EngDictationColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *EngDictationDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *EngDictationDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *EngDictationDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

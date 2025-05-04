// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// EngTbWordsDao is the data access object for table tb_words.
type EngTbWordsDao struct {
	table   string            // table is the underlying table name of the DAO.
	group   string            // group is the database configuration group name of current DAO.
	columns EngTbWordsColumns // columns contains all the column names of Table for convenient usage.
}

// EngTbWordsColumns defines and stores column names for table tb_words.
type EngTbWordsColumns struct {
	Id              string //
	Word            string // 单词
	EnPronunciation string // 英式发音
	UsPronunciation string // 美式发音
	Desc            string // 解释
}

// engTbWordsColumns holds the columns for table tb_words.
var engTbWordsColumns = EngTbWordsColumns{
	Id:              "id",
	Word:            "word",
	EnPronunciation: "en_pronunciation",
	UsPronunciation: "us_pronunciation",
	Desc:            "desc",
}

// NewEngTbWordsDao creates and returns a new DAO object for table data access.
func NewEngTbWordsDao() *EngTbWordsDao {
	return &EngTbWordsDao{
		group:   "eng",
		table:   "tb_words",
		columns: engTbWordsColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *EngTbWordsDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of current dao.
func (dao *EngTbWordsDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *EngTbWordsDao) Columns() EngTbWordsColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *EngTbWordsDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *EngTbWordsDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *EngTbWordsDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

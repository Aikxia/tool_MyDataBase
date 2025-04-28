// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// EngSpeakDao is the data access object for table speak.
type EngSpeakDao struct {
	table   string          // table is the underlying table name of the DAO.
	group   string          // group is the database configuration group name of current DAO.
	columns EngSpeakColumns // columns contains all the column names of Table for convenient usage.
}

// EngSpeakColumns defines and stores column names for table speak.
type EngSpeakColumns struct {
	Id           string //
	Conversation string //
	Accumulation string // 知识点积累
	MyExpression string // 想到但是表达不出来的话
	Sentence     string // 做题遇到的有价值句子
	Familiarity  string //
	Tag          string //
	Tag1         string //
	PieceTableId string // 对应peice的id
}

// engSpeakColumns holds the columns for table speak.
var engSpeakColumns = EngSpeakColumns{
	Id:           "id",
	Conversation: "conversation",
	Accumulation: "accumulation",
	MyExpression: "myExpression",
	Sentence:     "sentence",
	Familiarity:  "familiarity",
	Tag:          "tag",
	Tag1:         "tag1",
	PieceTableId: "pieceTableId",
}

// NewEngSpeakDao creates and returns a new DAO object for table data access.
func NewEngSpeakDao() *EngSpeakDao {
	return &EngSpeakDao{
		group:   "eng",
		table:   "speak",
		columns: engSpeakColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *EngSpeakDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of current dao.
func (dao *EngSpeakDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *EngSpeakDao) Columns() EngSpeakColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *EngSpeakDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *EngSpeakDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *EngSpeakDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

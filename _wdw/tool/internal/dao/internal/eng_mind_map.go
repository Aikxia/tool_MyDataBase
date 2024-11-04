// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// EngMindMapDao is the data access object for table mind_map.
type EngMindMapDao struct {
	table   string            // table is the underlying table name of the DAO.
	group   string            // group is the database configuration group name of current DAO.
	columns EngMindMapColumns // columns contains all the column names of Table for convenient usage.
}

// EngMindMapColumns defines and stores column names for table mind_map.
type EngMindMapColumns struct {
	Id                string //
	ChineseExpression string // 中文表达
	Collections       string // 组词
	Words             string // 句子或组词中需要注意的单词
	Association       string // 联想
	Sentences         string // 句子
	Grammer           string // 1=需要注意语法
	Imitation         string // 举一反三
	Familiarity       string // 熟悉度
	SenseGroup        string //
	SenseGroup1       string //
	SenseGroup2       string //
	SenseGroup2Desc   string //
	FirstMeetingDate  string //
}

// engMindMapColumns holds the columns for table mind_map.
var engMindMapColumns = EngMindMapColumns{
	Id:                "id",
	ChineseExpression: "chineseExpression",
	Collections:       "collections",
	Words:             "words",
	Association:       "association",
	Sentences:         "sentences",
	Grammer:           "grammer",
	Imitation:         "imitation",
	Familiarity:       "familiarity",
	SenseGroup:        "sense_group",
	SenseGroup1:       "sense_group_1",
	SenseGroup2:       "sense_group_2",
	SenseGroup2Desc:   "sense_group_2_desc",
	FirstMeetingDate:  "first_meeting_date",
}

// NewEngMindMapDao creates and returns a new DAO object for table data access.
func NewEngMindMapDao() *EngMindMapDao {
	return &EngMindMapDao{
		group:   "eng",
		table:   "mind_map",
		columns: engMindMapColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *EngMindMapDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of current dao.
func (dao *EngMindMapDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *EngMindMapDao) Columns() EngMindMapColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *EngMindMapDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *EngMindMapDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *EngMindMapDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// EngScheduleDaysDao is the data access object for table schedule_days.
type EngScheduleDaysDao struct {
	table   string                 // table is the underlying table name of the DAO.
	group   string                 // group is the database configuration group name of current DAO.
	columns EngScheduleDaysColumns // columns contains all the column names of Table for convenient usage.
}

// EngScheduleDaysColumns defines and stores column names for table schedule_days.
type EngScheduleDaysColumns struct {
	Id                string //
	LinkDate          string //
	Day1              string //
	Day2              string //
	Day3              string //
	Day5              string //
	Day8              string //
	Day13             string //
	Day21             string //
	Words             string //
	FlashAssociation  string // 背单词时联想到的中文含义但是就是想不起来对应的英文
	Sentences         string // 方便记忆这些词的组句,a_=article
	ASourceAndWords   string // 列举出所有单词的sql
	AWordAndSentences string // 词汇分类相关自此开始
	AWordDictation    string // 需要听写的有句子的单词
	SWordsSql         string // 词汇原始记录sql,s_=sort
	SAssociation      string // 联想的具体内容
	SWordDictation    string //
	WordsSql          string // 汇总不重复的词语sql
	OutRangeWords     string //
	SourceAndContents string // 出处和记录汇总
}

// engScheduleDaysColumns holds the columns for table schedule_days.
var engScheduleDaysColumns = EngScheduleDaysColumns{
	Id:                "id",
	LinkDate:          "link_date",
	Day1:              "day1",
	Day2:              "day2",
	Day3:              "day3",
	Day5:              "day5",
	Day8:              "day8",
	Day13:             "day13",
	Day21:             "day21",
	Words:             "words",
	FlashAssociation:  "flashAssociation",
	Sentences:         "sentences",
	ASourceAndWords:   "a_sourceAndWords",
	AWordAndSentences: "a_wordAndSentences",
	AWordDictation:    "a_wordDictation",
	SWordsSql:         "s_wordsSql",
	SAssociation:      "s_association",
	SWordDictation:    "s_wordDictation",
	WordsSql:          "wordsSql",
	OutRangeWords:     "outRangeWords",
	SourceAndContents: "sourceAndContents",
}

// NewEngScheduleDaysDao creates and returns a new DAO object for table data access.
func NewEngScheduleDaysDao() *EngScheduleDaysDao {
	return &EngScheduleDaysDao{
		group:   "eng",
		table:   "schedule_days",
		columns: engScheduleDaysColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *EngScheduleDaysDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of current dao.
func (dao *EngScheduleDaysDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *EngScheduleDaysDao) Columns() EngScheduleDaysColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *EngScheduleDaysDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *EngScheduleDaysDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *EngScheduleDaysDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

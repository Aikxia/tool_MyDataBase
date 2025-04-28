// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// EngWrittingDao is the data access object for table writting.
type EngWrittingDao struct {
	table   string             // table is the underlying table name of the DAO.
	group   string             // group is the database configuration group name of current DAO.
	columns EngWrittingColumns // columns contains all the column names of Table for convenient usage.
}

// EngWrittingColumns defines and stores column names for table writting.
type EngWrittingColumns struct {
	Id                     string //
	Word                   string // 句子或组词中需要注意的单词
	Collections            string // 组词
	Sentences              string // 句子
	Grammer                string // 1=需要注意语法
	Translation            string // 需要注意含义
	Note                   string //
	SynonymousSubstitution string // 同义替换
	Idiom                  string // 成语，俗语
	Imitation              string // 举一反三
	Familiarity            string // 熟悉度
	Tag                    string //
	PieceTableId           string // 对应peice的id
	WordsSetAndParagraph   string // 一组词以及根据他生成的段落
}

// engWrittingColumns holds the columns for table writting.
var engWrittingColumns = EngWrittingColumns{
	Id:                     "id",
	Word:                   "word",
	Collections:            "collections",
	Sentences:              "sentences",
	Grammer:                "grammer",
	Translation:            "translation",
	Note:                   "note",
	SynonymousSubstitution: "synonymousSubstitution",
	Idiom:                  "idiom",
	Imitation:              "imitation",
	Familiarity:            "familiarity",
	Tag:                    "tag",
	PieceTableId:           "pieceTableId",
	WordsSetAndParagraph:   "wordsSetAndParagraph",
}

// NewEngWrittingDao creates and returns a new DAO object for table data access.
func NewEngWrittingDao() *EngWrittingDao {
	return &EngWrittingDao{
		group:   "eng",
		table:   "writting",
		columns: engWrittingColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *EngWrittingDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of current dao.
func (dao *EngWrittingDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *EngWrittingDao) Columns() EngWrittingColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *EngWrittingDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *EngWrittingDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *EngWrittingDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

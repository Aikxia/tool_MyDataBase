// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// EngListenDao is the data access object for table listen.
type EngListenDao struct {
	table   string           // table is the underlying table name of the DAO.
	group   string           // group is the database configuration group name of current DAO.
	columns EngListenColumns // columns contains all the column names of Table for convenient usage.
}

// EngListenColumns defines and stores column names for table listen.
type EngListenColumns struct {
	Id                         string //
	Source1                    string // 更细的来源比如视频的时间戳
	FiratSentences             string // 最开始听出的句子
	CorrectSentences           string // 正确真正的句子
	FirstAndCorrectCollections string //
	Trans                      string // 不懂中文意思
	Note                       string // 笔记记录听写，读法，选项总结等
	NewWords                   string // 生词
	Collections                string // 组词
	Err2Others                 string // 听成的其他单词
	Weakening                  string // 弱读
	Rewrite                    string // 改写
	GeneralConj                string // 总结听不出来的连词
	Stress                     string // 重音
	Repeat                     string // 需要我反复读提高熟练度
	FamiliarityListen          string //
	WrongMean                  string // 1=会错意了
	PieceTableId               string // 对应peice的id
	LinkWhenListen             string // 做听力时可以从这些方面联想
	RetellAndContrast          string // 复述并对比
}

// engListenColumns holds the columns for table listen.
var engListenColumns = EngListenColumns{
	Id:                         "id",
	Source1:                    "source1",
	FiratSentences:             "firatSentences",
	CorrectSentences:           "correctSentences",
	FirstAndCorrectCollections: "firstAndCorrectCollections",
	Trans:                      "trans",
	Note:                       "note",
	NewWords:                   "newWords",
	Collections:                "collections",
	Err2Others:                 "err2others",
	Weakening:                  "weakening",
	Rewrite:                    "rewrite",
	GeneralConj:                "generalConj",
	Stress:                     "stress",
	Repeat:                     "repeat",
	FamiliarityListen:          "familiarity_listen",
	WrongMean:                  "wrongMean",
	PieceTableId:               "pieceTableId",
	LinkWhenListen:             "linkWhenListen",
	RetellAndContrast:          "retellAndContrast",
}

// NewEngListenDao creates and returns a new DAO object for table data access.
func NewEngListenDao() *EngListenDao {
	return &EngListenDao{
		group:   "eng",
		table:   "listen",
		columns: engListenColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *EngListenDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of current dao.
func (dao *EngListenDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *EngListenDao) Columns() EngListenColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *EngListenDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *EngListenDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *EngListenDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

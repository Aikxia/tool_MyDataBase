// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// EngNetworkDao is the data access object for table network.
type EngNetworkDao struct {
	table   string            // table is the underlying table name of the DAO.
	group   string            // group is the database configuration group name of current DAO.
	columns EngNetworkColumns // columns contains all the column names of Table for convenient usage.
}

// EngNetworkColumns defines and stores column names for table network.
type EngNetworkColumns struct {
	Id               string //
	Idea             string // 单词或中文知识点
	Inputs           string //
	Group            string //
	Distinction      string //
	Group1           string //
	Distinction1     string //
	Group2           string //
	Distinction2     string //
	OtherGroup       string //
	OtherDistinction string //
	SimilarPhonetic  string // 发音一样或者很接近的词
	SimilarSpelling  string // 形近区分
	Synonym          string // 近义以及区分
	Collections      string // 组词
	Association      string // 联想，连接旧知识点
	Output           string // 输出
	CompressAndTeach string // 压缩知识点, 教别人这个知识点时我会说
	TransInENG       string // 自己用英语描述这个知识点
	Summary          string // 总结
	Forecast         string // 预测会在哪里出错,比如是发音还是语法
	Custom           string // 符合习俗和习惯
	Netspeak         string // 网络用语
	FirstMeetingDate string //
	QA               string // 提问和找到的答案
	Other            string //
	Level            string // 级别数字越小越花时间了解
}

// engNetworkColumns holds the columns for table network.
var engNetworkColumns = EngNetworkColumns{
	Id:               "id",
	Idea:             "idea",
	Inputs:           "inputs",
	Group:            "group",
	Distinction:      "distinction",
	Group1:           "group1",
	Distinction1:     "distinction1",
	Group2:           "group2",
	Distinction2:     "distinction2",
	OtherGroup:       "otherGroup",
	OtherDistinction: "otherDistinction",
	SimilarPhonetic:  "similarPhonetic",
	SimilarSpelling:  "similarSpelling",
	Synonym:          "synonym",
	Collections:      "collections",
	Association:      "association",
	Output:           "output",
	CompressAndTeach: "compressAndTeach",
	TransInENG:       "transInENG",
	Summary:          "summary",
	Forecast:         "forecast",
	Custom:           "custom",
	Netspeak:         "netspeak",
	FirstMeetingDate: "first_meeting_date",
	QA:               "QA",
	Other:            "other",
	Level:            "level",
}

// NewEngNetworkDao creates and returns a new DAO object for table data access.
func NewEngNetworkDao() *EngNetworkDao {
	return &EngNetworkDao{
		group:   "eng",
		table:   "network",
		columns: engNetworkColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *EngNetworkDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of current dao.
func (dao *EngNetworkDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *EngNetworkDao) Columns() EngNetworkColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *EngNetworkDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *EngNetworkDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *EngNetworkDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

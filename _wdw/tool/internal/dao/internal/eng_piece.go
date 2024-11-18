// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// EngPieceDao is the data access object for table piece.
type EngPieceDao struct {
	table   string          // table is the underlying table name of the DAO.
	group   string          // group is the database configuration group name of current DAO.
	columns EngPieceColumns // columns contains all the column names of Table for convenient usage.
}

// EngPieceColumns defines and stores column names for table piece.
type EngPieceColumns struct {
	Id                   string //
	Level                string // 难度等级
	FirstMeetingDate     string //
	Source               string // 来源
	Source1              string // 来源1
	Content              string // 内容，听力文章的总结
	Link                 string // 网络链接
	Topic                string //
	Type                 string // 1=是听力相关 2=阅读完整文章
	MainIdeaAndShorthand string // 主旨和速记
}

// engPieceColumns holds the columns for table piece.
var engPieceColumns = EngPieceColumns{
	Id:                   "id",
	Level:                "level",
	FirstMeetingDate:     "first_meeting_date",
	Source:               "source",
	Source1:              "source1",
	Content:              "content",
	Link:                 "link",
	Topic:                "topic",
	Type:                 "type",
	MainIdeaAndShorthand: "mainIdeaAndShorthand",
}

// NewEngPieceDao creates and returns a new DAO object for table data access.
func NewEngPieceDao() *EngPieceDao {
	return &EngPieceDao{
		group:   "eng",
		table:   "piece",
		columns: engPieceColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *EngPieceDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of current dao.
func (dao *EngPieceDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *EngPieceDao) Columns() EngPieceColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *EngPieceDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *EngPieceDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *EngPieceDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

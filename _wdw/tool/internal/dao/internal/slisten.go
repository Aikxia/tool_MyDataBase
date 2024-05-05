// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// SlistenDao is the data access object for table listen.
type SlistenDao struct {
	table   string         // table is the underlying table name of the DAO.
	group   string         // group is the database configuration group name of current DAO.
	columns SlistenColumns // columns contains all the column names of Table for convenient usage.
}

// SlistenColumns defines and stores column names for table listen.
type SlistenColumns struct {
	Id                string //
	Sentences         string //
	Linking           string //
	Weakening         string //
	Contraction       string //
	Stress            string //
	ErrToOtherWords   string //
	FamiliarityListen string //
	FirstMeetingDate  string //
	Topic             string //
}

// slistenColumns holds the columns for table listen.
var slistenColumns = SlistenColumns{
	Id:                "id",
	Sentences:         "sentences",
	Linking:           "linking",
	Weakening:         "weakening",
	Contraction:       "contraction",
	Stress:            "stress",
	ErrToOtherWords:   "err_to_other_words",
	FamiliarityListen: "familiarity_listen",
	FirstMeetingDate:  "first_meeting_date",
	Topic:             "topic",
}

// NewSlistenDao creates and returns a new DAO object for table data access.
func NewSlistenDao() *SlistenDao {
	return &SlistenDao{
		group:   "s",
		table:   "listen",
		columns: slistenColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *SlistenDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of current dao.
func (dao *SlistenDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *SlistenDao) Columns() SlistenColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *SlistenDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *SlistenDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *SlistenDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

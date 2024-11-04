// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// EngReadingDao is the data access object for table reading.
type EngReadingDao struct {
	table   string            // table is the underlying table name of the DAO.
	group   string            // group is the database configuration group name of current DAO.
	columns EngReadingColumns // columns contains all the column names of Table for convenient usage.
}

// EngReadingColumns defines and stores column names for table reading.
type EngReadingColumns struct {
	Id           string //
	Article      string //
	Question     string //
	Anwser       string //
	Question1    string //
	Anwser1      string //
	Question2    string //
	Anwser2      string //
	Question3    string //
	Anwser3      string //
	Question4    string //
	Anwser4      string //
	Question5    string //
	Anwser5      string //
	Tag          string //
	PieceTableId string // 对应peice的id
}

// engReadingColumns holds the columns for table reading.
var engReadingColumns = EngReadingColumns{
	Id:           "id",
	Article:      "article",
	Question:     "question",
	Anwser:       "anwser",
	Question1:    "question1",
	Anwser1:      "anwser1",
	Question2:    "question2",
	Anwser2:      "anwser2",
	Question3:    "question3",
	Anwser3:      "anwser3",
	Question4:    "question4",
	Anwser4:      "anwser4",
	Question5:    "question5",
	Anwser5:      "anwser5",
	Tag:          "tag",
	PieceTableId: "pieceTableId",
}

// NewEngReadingDao creates and returns a new DAO object for table data access.
func NewEngReadingDao() *EngReadingDao {
	return &EngReadingDao{
		group:   "eng",
		table:   "reading",
		columns: engReadingColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *EngReadingDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of current dao.
func (dao *EngReadingDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *EngReadingDao) Columns() EngReadingColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *EngReadingDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *EngReadingDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *EngReadingDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

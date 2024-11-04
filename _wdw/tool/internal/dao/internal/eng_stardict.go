// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// EngStardictDao is the data access object for table stardict.
type EngStardictDao struct {
	table   string             // table is the underlying table name of the DAO.
	group   string             // group is the database configuration group name of current DAO.
	columns EngStardictColumns // columns contains all the column names of Table for convenient usage.
}

// EngStardictColumns defines and stores column names for table stardict.
type EngStardictColumns struct {
	Id                         string //
	Word                       string //
	Sw                         string //
	Phonetic                   string //
	PhoneticSimilar            string // 发音一样或者很接近的词
	Definition                 string //
	Translation                string //
	OtherTrans                 string //
	TranslationMyselfInChinese string //
	TranslationMyselfInEnglish string //
	Pos                        string //
	Collins                    string //
	Oxford                     string //
	Tag                        string //
	Bnc                        string //
	Frq                        string //
	Exchange                   string //
	Detail                     string //
	Audio                      string //
	SenseGroupEudic            string //
	SenseGroupDescEudic        string //
	SenseGroup                 string //
	SenseGroup1                string //
	SenseGroup2                string //
	SenseGroup2Desc            string //
	SimilarWordSpelling        string // 形近区分
	SynonymGroup               string // 近义区分所属词组
	SynonymGroupDesc           string // 近义区分所属词描述
	Antonym                    string //
	FirstMeetingDate           string //
	FamiliarityRead            string //
	FamiliarityListen          string //
	FamiliarityWrite           string //
	FamiliaritySpeak           string //
	Write                      string // 写作时用到的组合
	Speak                      string // 口语时用到的组合
	PrimaryAssociation         string // 首要联想
	CommonCollection           string //
	Sentences                  string // 组句
	Root                       string // 含义或者已经不是单词型的词根
	RootExchange               string // 单词词性变化后的变形所属于的词根分组
	Affix                      string // 词缀及解释
	Suffix                     string //
	PrimaryInSenseGroup        string // 在意群里是领头羊的地位，根节点。格式：0,1,2 表示在三个意群里都是根节点
}

// engStardictColumns holds the columns for table stardict.
var engStardictColumns = EngStardictColumns{
	Id:                         "id",
	Word:                       "word",
	Sw:                         "sw",
	Phonetic:                   "phonetic",
	PhoneticSimilar:            "phonetic_similar",
	Definition:                 "definition",
	Translation:                "translation",
	OtherTrans:                 "other_trans",
	TranslationMyselfInChinese: "translation_myself_inChinese",
	TranslationMyselfInEnglish: "translation_myself_inEnglish",
	Pos:                        "pos",
	Collins:                    "collins",
	Oxford:                     "oxford",
	Tag:                        "tag",
	Bnc:                        "bnc",
	Frq:                        "frq",
	Exchange:                   "exchange",
	Detail:                     "detail",
	Audio:                      "audio",
	SenseGroupEudic:            "sense_group_eudic",
	SenseGroupDescEudic:        "sense_group_desc_eudic",
	SenseGroup:                 "sense_group",
	SenseGroup1:                "sense_group_1",
	SenseGroup2:                "sense_group_2",
	SenseGroup2Desc:            "sense_group_2_desc",
	SimilarWordSpelling:        "similar_word_spelling",
	SynonymGroup:               "synonym_group",
	SynonymGroupDesc:           "synonym_group_desc",
	Antonym:                    "antonym",
	FirstMeetingDate:           "first_meeting_date",
	FamiliarityRead:            "familiarity_read",
	FamiliarityListen:          "familiarity_listen",
	FamiliarityWrite:           "familiarity_write",
	FamiliaritySpeak:           "familiarity_speak",
	Write:                      "write",
	Speak:                      "speak",
	PrimaryAssociation:         "primary_association",
	CommonCollection:           "common_collection",
	Sentences:                  "sentences",
	Root:                       "root",
	RootExchange:               "root_exchange",
	Affix:                      "affix",
	Suffix:                     "suffix",
	PrimaryInSenseGroup:        "primary_in_sense_group",
}

// NewEngStardictDao creates and returns a new DAO object for table data access.
func NewEngStardictDao() *EngStardictDao {
	return &EngStardictDao{
		group:   "eng",
		table:   "stardict",
		columns: engStardictColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *EngStardictDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of current dao.
func (dao *EngStardictDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *EngStardictDao) Columns() EngStardictColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *EngStardictDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *EngStardictDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *EngStardictDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

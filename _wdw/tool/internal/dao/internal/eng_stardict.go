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
	Id                    string //
	Word                  string //
	Sw                    string //
	Phonetic              string //
	PhoneticSimilar       string // 发音一样或者很接近的词
	AbbreviationSpeak     string // 容易搞混淆的缩读
	SpellSimilar          string // 形近区分
	Definition            string //
	Translation           string //
	OtherTrans            string //
	TransCN               string // 自己觉得实用的翻译的意思集合的顺序
	TransEN               string // 自己翻译的英英互译
	Pos                   string //
	Collins               string //
	Oxford                string //
	Tag                   string //
	Bnc                   string //
	Frq                   string //
	Exchange              string // | 类型 | 说明                                                       |  | ---- | ---------------------------------------------------------- |  | p    | 过去式（did）                                              |  | d    | 过去分词（done）                                           |  | i    | 现在分词（doing）                                          |  | 3    | 第三人称单数（does）                                       |  | r    | 形容词比较级（-er）                                        |  | t    | 形容词最高级（-est）                                       |  | s    | 名词复数形式                                               |  | 0    | Lemma，如 perceived 的 Lemma 是 perceive                   |  | 1    | Lemma 的变换形式，比如 s 代表 apples 是其 lemma 的复数形式 |
	Detail                string //
	Audio                 string // 音频位置
	SenseGroupEudic       string //
	SenseGroupDescEudic   string //
	SenseGroup            string //
	SenseGroup1           string //
	SenseGroup2           string //
	SenseGroup2Desc       string //
	SynonymGroup          string // 近义区分所属词组
	SynonymGroupDesc      string // 近义区分所属词描述
	Antonym               string //
	FirstMeetingDate      string //
	FamiliarityRead       string //
	FamiliarityListen     string //
	FamiliarityWrite      string //
	FamiliaritySpeak      string //
	Write                 string // 写作时用到的组合
	Speak                 string // 口语时用到的组合
	PrimaryAssociation    string // 首要联想
	CommonCollection      string //
	Sentences             string // 组句
	Root                  string // 含义或者已经不是单词型的词根
	RootExchange          string // 单词词性变化后的变形所属于的词根分组
	Affix                 string // 词缀及解释
	Suffix                string //
	Association           string // 联想，连接旧知识点
	Output                string // 输出
	CompressAndTeach      string // 压缩知识点, 教别人这个知识点时我会说
	Custom                string // 符合习俗和习惯
	AssociationTips       string // 可能用得到的联想关键词
	CheckEveryday         string // 暂时需要每天都看的单词
	Mark                  string // 标记，比如已经进行过联想（4000频率以下）
	DictationExtra        string // 额外的补充信息
	NeedntDictation       string // 1=不用再听写
	ErrRecordDictation    string // 经常写错的记录
	AllDictation          string // 听写次数
	ErrDictation          string // 错误次数
	BackTrans             string // 回译
	RealFamiliarityRead   string // mark之后(新的记忆时间戳)，也就是联想(主要是从中文意思切入)后.  阅读生词标记：  1 完全掌握  2表示0000日期的但是看到却没第一时间想起意思；或者实际上记的意思不是很正确的  3 表示短语或者是构成词，缩写组合，词根等  4 词汇加s或者变形，比较级等  5 地名，人名
	RealFamiliarityListen string // 1=不用听写
	RealFamiliarityWrite  string //
	RealFamiliaritySpeak  string //
	Idiom                 string // 习语的句子或短语
	CorrectPronunciation  string // 需要纠正发音，记录产生这个想法的时间
	CNtoEN                string // 想用英语表达思考时想不起来单词
	CNtoENTips            string // 想不起来的关键概念
	CollectionsWrite      string // 可以自己拿去写文章用的短语
	CollectionsSpeak      string //
	CollectionsListen     string // 主要用于区分易错的短语连读等
	PhoneticTBWord        string // 新音标
}

// engStardictColumns holds the columns for table stardict.
var engStardictColumns = EngStardictColumns{
	Id:                    "id",
	Word:                  "word",
	Sw:                    "sw",
	Phonetic:              "phonetic",
	PhoneticSimilar:       "phoneticSimilar",
	AbbreviationSpeak:     "abbreviationSpeak",
	SpellSimilar:          "spellSimilar",
	Definition:            "definition",
	Translation:           "translation",
	OtherTrans:            "otherTrans",
	TransCN:               "transCN",
	TransEN:               "transEN",
	Pos:                   "pos",
	Collins:               "collins",
	Oxford:                "oxford",
	Tag:                   "tag",
	Bnc:                   "bnc",
	Frq:                   "frq",
	Exchange:              "exchange",
	Detail:                "detail",
	Audio:                 "audio",
	SenseGroupEudic:       "senseGroupEudic",
	SenseGroupDescEudic:   "senseGroupDescEudic",
	SenseGroup:            "senseGroup",
	SenseGroup1:           "senseGroup1",
	SenseGroup2:           "senseGroup2",
	SenseGroup2Desc:       "senseGroup2Desc",
	SynonymGroup:          "synonymGroup",
	SynonymGroupDesc:      "synonymGroupDesc",
	Antonym:               "antonym",
	FirstMeetingDate:      "firstMeetingDate",
	FamiliarityRead:       "familiarityRead",
	FamiliarityListen:     "familiarityListen",
	FamiliarityWrite:      "familiarityWrite",
	FamiliaritySpeak:      "familiaritySpeak",
	Write:                 "write",
	Speak:                 "speak",
	PrimaryAssociation:    "primary_association",
	CommonCollection:      "common_collection",
	Sentences:             "sentences",
	Root:                  "root",
	RootExchange:          "root_exchange",
	Affix:                 "affix",
	Suffix:                "suffix",
	Association:           "association",
	Output:                "output",
	CompressAndTeach:      "compressAndTeach",
	Custom:                "custom",
	AssociationTips:       "associationTips",
	CheckEveryday:         "checkEveryday",
	Mark:                  "mark",
	DictationExtra:        "dictationExtra",
	NeedntDictation:       "needntDictation",
	ErrRecordDictation:    "errRecordDictation",
	AllDictation:          "allDictation",
	ErrDictation:          "errDictation",
	BackTrans:             "backTrans",
	RealFamiliarityRead:   "realFamiliarityRead",
	RealFamiliarityListen: "realFamiliarityListen",
	RealFamiliarityWrite:  "realFamiliarityWrite",
	RealFamiliaritySpeak:  "realFamiliaritySpeak",
	Idiom:                 "idiom",
	CorrectPronunciation:  "correctPronunciation",
	CNtoEN:                "CNtoEN",
	CNtoENTips:            "CNtoENTips",
	CollectionsWrite:      "collectionsWrite",
	CollectionsSpeak:      "collectionsSpeak",
	CollectionsListen:     "collectionsListen",
	PhoneticTBWord:        "phoneticTBWord",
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

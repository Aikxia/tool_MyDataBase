// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// EngStardict is the golang structure for table eng_stardict.
type EngStardict struct {
	Id                    int         `json:"id"                      orm:"id"                    ` //
	Word                  string      `json:"word"                    orm:"word"                  ` //
	Sw                    string      `json:"sw"                      orm:"sw"                    ` //
	Phonetic              string      `json:"phonetic"                orm:"phonetic"              ` //
	PhoneticSimilar       string      `json:"phonetic_similar"        orm:"phoneticSimilar"       ` // 发音一样或者很接近的词
	AbbreviationSpeak     string      `json:"abbreviation_speak"      orm:"abbreviationSpeak"     ` // 容易搞混淆的缩读
	SpellSimilar          string      `json:"spell_similar"           orm:"spellSimilar"          ` // 形近区分
	Definition            string      `json:"definition"              orm:"definition"            ` //
	Translation           string      `json:"translation"             orm:"translation"           ` //
	OtherTrans            string      `json:"other_trans"             orm:"otherTrans"            ` //
	TransCN               string      `json:"trans_cn"                orm:"transCN"               ` // 自己觉得实用的翻译的意思集合的顺序
	TransEN               string      `json:"trans_en"                orm:"transEN"               ` // 自己翻译的英英互译
	Pos                   string      `json:"pos"                     orm:"pos"                   ` //
	Collins               int         `json:"collins"                 orm:"collins"               ` //
	Oxford                int         `json:"oxford"                  orm:"oxford"                ` //
	Tag                   string      `json:"tag"                     orm:"tag"                   ` //
	Bnc                   int         `json:"bnc"                     orm:"bnc"                   ` //
	Frq                   int         `json:"frq"                     orm:"frq"                   ` //
	Exchange              string      `json:"exchange"                orm:"exchange"              ` // | 类型 | 说明                                                       |  | ---- | ---------------------------------------------------------- |  | p    | 过去式（did）                                              |  | d    | 过去分词（done）                                           |  | i    | 现在分词（doing）                                          |  | 3    | 第三人称单数（does）                                       |  | r    | 形容词比较级（-er）                                        |  | t    | 形容词最高级（-est）                                       |  | s    | 名词复数形式                                               |  | 0    | Lemma，如 perceived 的 Lemma 是 perceive                   |  | 1    | Lemma 的变换形式，比如 s 代表 apples 是其 lemma 的复数形式 |
	Detail                string      `json:"detail"                  orm:"detail"                ` //
	Audio                 string      `json:"audio"                   orm:"audio"                 ` // 音频位置
	SenseGroupEudic       string      `json:"sense_group_eudic"       orm:"senseGroupEudic"       ` //
	SenseGroupDescEudic   string      `json:"sense_group_desc_eudic"  orm:"senseGroupDescEudic"   ` //
	SenseGroup            string      `json:"sense_group"             orm:"senseGroup"            ` //
	SenseGroup1           string      `json:"sense_group_1"           orm:"senseGroup1"           ` //
	SenseGroup2           string      `json:"sense_group_2"           orm:"senseGroup2"           ` //
	SenseGroup2Desc       string      `json:"sense_group_2_desc"      orm:"senseGroup2Desc"       ` //
	SynonymGroup          string      `json:"synonym_group"           orm:"synonymGroup"          ` // 近义区分所属词组
	SynonymGroupDesc      string      `json:"synonym_group_desc"      orm:"synonymGroupDesc"      ` // 近义区分所属词描述
	Antonym               string      `json:"antonym"                 orm:"antonym"               ` //
	FirstMeetingDate      string      `json:"first_meeting_date"      orm:"firstMeetingDate"      ` //
	FamiliarityRead       int         `json:"familiarity_read"        orm:"familiarityRead"       ` //
	FamiliarityListen     int         `json:"familiarity_listen"      orm:"familiarityListen"     ` //
	FamiliarityWrite      int         `json:"familiarity_write"       orm:"familiarityWrite"      ` //
	FamiliaritySpeak      int         `json:"familiarity_speak"       orm:"familiaritySpeak"      ` //
	Write                 string      `json:"write"                   orm:"write"                 ` // 写作时用到的组合
	Speak                 string      `json:"speak"                   orm:"speak"                 ` // 口语时用到的组合
	PrimaryAssociation    string      `json:"primary_association"     orm:"primary_association"   ` // 首要联想
	CommonCollection      string      `json:"common_collection"       orm:"common_collection"     ` //
	Sentences             string      `json:"sentences"               orm:"sentences"             ` // 组句
	Root                  string      `json:"root"                    orm:"root"                  ` // 含义或者已经不是单词型的词根
	RootExchange          string      `json:"root_exchange"           orm:"root_exchange"         ` // 单词词性变化后的变形所属于的词根分组
	Affix                 string      `json:"affix"                   orm:"affix"                 ` // 词缀及解释
	Suffix                string      `json:"suffix"                  orm:"suffix"                ` //
	Association           string      `json:"association"             orm:"association"           ` // 联想，连接旧知识点
	Output                string      `json:"output"                  orm:"output"                ` // 输出
	CompressAndTeach      string      `json:"compress_and_teach"      orm:"compressAndTeach"      ` // 压缩知识点, 教别人这个知识点时我会说
	Custom                string      `json:"custom"                  orm:"custom"                ` // 符合习俗和习惯
	AssociationTips       string      `json:"association_tips"        orm:"associationTips"       ` // 可能用得到的联想关键词
	CheckEveryday         string      `json:"check_everyday"          orm:"checkEveryday"         ` // 暂时需要每天都看的单词
	Mark                  string      `json:"mark"                    orm:"mark"                  ` // 标记，比如已经进行过联想（4000频率以下）
	DictationExtra        string      `json:"dictation_extra"         orm:"dictationExtra"        ` // 额外的补充信息
	NeedntDictation       int         `json:"neednt_dictation"        orm:"needntDictation"       ` // 1=不用再听写
	ErrRecordDictation    string      `json:"err_record_dictation"    orm:"errRecordDictation"    ` // 经常写错的记录
	AllDictation          int         `json:"all_dictation"           orm:"allDictation"          ` // 听写次数
	ErrDictation          int         `json:"err_dictation"           orm:"errDictation"          ` // 错误次数
	BackTrans             string      `json:"back_trans"              orm:"backTrans"             ` // 回译
	RealFamiliarityRead   int         `json:"real_familiarity_read"   orm:"realFamiliarityRead"   ` // mark之后(新的记忆时间戳)，也就是联想(主要是从中文意思切入)后.  阅读生词标记：  1 完全掌握  2表示0000日期的但是看到却没第一时间想起意思；或者实际上记的意思不是很正确的  3 表示短语或者是构成词，缩写组合，词根等  4 词汇加s或者变形，比较级等  5 地名，人名
	RealFamiliarityListen int         `json:"real_familiarity_listen" orm:"realFamiliarityListen" ` // 1=不用听写
	RealFamiliarityWrite  int         `json:"real_familiarity_write"  orm:"realFamiliarityWrite"  ` //
	RealFamiliaritySpeak  int         `json:"real_familiarity_speak"  orm:"realFamiliaritySpeak"  ` //
	Idiom                 string      `json:"idiom"                   orm:"idiom"                 ` // 习语的句子或短语
	CorrectPronunciation  *gtime.Time `json:"correct_pronunciation"   orm:"correctPronunciation"  ` // 需要纠正发音，记录产生这个想法的时间
	CNtoEN                *gtime.Time `json:"c_nto_en"                orm:"CNtoEN"                ` // 想用英语表达思考时想不起来单词
	CNtoENTips            string      `json:"c_nto_en_tips"           orm:"CNtoENTips"            ` // 想不起来的关键概念
	CollectionsWrite      string      `json:"collections_write"       orm:"collectionsWrite"      ` // 可以自己拿去写文章用的短语
	CollectionsSpeak      string      `json:"collections_speak"       orm:"collectionsSpeak"      ` //
	CollectionsListen     string      `json:"collections_listen"      orm:"collectionsListen"     ` // 主要用于区分易错的短语连读等
	PhoneticTBWord        string      `json:"phonetic_tb_word"        orm:"phoneticTBWord"        ` // 新音标
}

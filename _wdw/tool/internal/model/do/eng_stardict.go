// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// EngStardict is the golang structure of table stardict for DAO operations like Where/Data.
type EngStardict struct {
	g.Meta                `orm:"table:stardict, do:true"`
	Id                    interface{} //
	Word                  interface{} //
	Sw                    interface{} //
	Phonetic              interface{} //
	PhoneticSimilar       interface{} // 发音一样或者很接近的词
	AbbreviationSpeak     interface{} // 容易搞混淆的缩读
	SpellSimilar          interface{} // 形近区分
	Definition            interface{} //
	Translation           interface{} //
	OtherTrans            interface{} //
	TransCN               interface{} // 自己觉得实用的翻译的意思集合的顺序
	TransEN               interface{} // 自己翻译的英英互译
	Pos                   interface{} //
	Collins               interface{} //
	Oxford                interface{} //
	Tag                   interface{} //
	Bnc                   interface{} //
	Frq                   interface{} //
	Exchange              interface{} // | 类型 | 说明                                                       |  | ---- | ---------------------------------------------------------- |  | p    | 过去式（did）                                              |  | d    | 过去分词（done）                                           |  | i    | 现在分词（doing）                                          |  | 3    | 第三人称单数（does）                                       |  | r    | 形容词比较级（-er）                                        |  | t    | 形容词最高级（-est）                                       |  | s    | 名词复数形式                                               |  | 0    | Lemma，如 perceived 的 Lemma 是 perceive                   |  | 1    | Lemma 的变换形式，比如 s 代表 apples 是其 lemma 的复数形式 |
	Detail                interface{} //
	Audio                 interface{} // 音频位置
	SenseGroupEudic       interface{} //
	SenseGroupDescEudic   interface{} //
	SenseGroup            interface{} //
	SenseGroup1           interface{} //
	SenseGroup2           interface{} //
	SenseGroup2Desc       interface{} //
	SynonymGroup          interface{} // 近义区分所属词组
	SynonymGroupDesc      interface{} // 近义区分所属词描述
	Antonym               interface{} //
	FirstMeetingDate      interface{} //
	FamiliarityRead       interface{} //
	FamiliarityListen     interface{} //
	FamiliarityWrite      interface{} //
	FamiliaritySpeak      interface{} //
	Write                 interface{} // 写作时用到的组合
	Speak                 interface{} // 口语时用到的组合
	PrimaryAssociation    interface{} // 首要联想
	CommonCollection      interface{} //
	Sentences             interface{} // 组句
	Root                  interface{} // 含义或者已经不是单词型的词根
	RootExchange          interface{} // 单词词性变化后的变形所属于的词根分组
	Affix                 interface{} // 词缀及解释
	Suffix                interface{} //
	Association           interface{} // 联想，连接旧知识点
	Output                interface{} // 输出
	CompressAndTeach      interface{} // 压缩知识点, 教别人这个知识点时我会说
	Custom                interface{} // 符合习俗和习惯
	AssociationTips       interface{} // 可能用得到的联想关键词
	CheckEveryday         interface{} // 暂时需要每天都看的单词
	Mark                  interface{} // 标记，比如已经进行过联想（4000频率以下）
	DictationExtra        interface{} // 额外的补充信息
	NeedntDictation       interface{} // 1=不用再听写
	ErrRecordDictation    interface{} // 经常写错的记录
	AllDictation          interface{} // 听写次数
	ErrDictation          interface{} // 错误次数
	BackTrans             interface{} // 回译
	RealFamiliarityRead   interface{} // mark之后(新的记忆时间戳)，也就是联想(主要是从中文意思切入)后.  阅读生词标记：  1 完全掌握  2表示0000日期的但是看到却没第一时间想起意思；或者实际上记的意思不是很正确的  3 表示短语或者是构成词，缩写组合，词根等  4 词汇加s或者变形，比较级等  5 地名，人名
	RealFamiliarityListen interface{} // 1=不用听写
	RealFamiliarityWrite  interface{} //
	RealFamiliaritySpeak  interface{} //
	Idiom                 interface{} // 习语的句子或短语
	CorrectPronunciation  *gtime.Time // 需要纠正发音，记录产生这个想法的时间
	CNtoEN                *gtime.Time // 想用英语表达思考时想不起来单词
	CNtoENTips            interface{} // 想不起来的关键概念
	CollectionsWrite      interface{} // 可以自己拿去写文章用的短语
	CollectionsSpeak      interface{} //
	CollectionsListen     interface{} // 主要用于区分易错的短语连读等
	PhoneticTBWord        interface{} // 新音标
}

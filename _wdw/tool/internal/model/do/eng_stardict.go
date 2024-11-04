// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// EngStardict is the golang structure of table stardict for DAO operations like Where/Data.
type EngStardict struct {
	g.Meta                     `orm:"table:stardict, do:true"`
	Id                         interface{} //
	Word                       interface{} //
	Sw                         interface{} //
	Phonetic                   interface{} //
	PhoneticSimilar            interface{} // 发音一样或者很接近的词
	Definition                 interface{} //
	Translation                interface{} //
	OtherTrans                 interface{} //
	TranslationMyselfInChinese interface{} //
	TranslationMyselfInEnglish interface{} //
	Pos                        interface{} //
	Collins                    interface{} //
	Oxford                     interface{} //
	Tag                        interface{} //
	Bnc                        interface{} //
	Frq                        interface{} //
	Exchange                   interface{} //
	Detail                     interface{} //
	Audio                      interface{} //
	SenseGroupEudic            interface{} //
	SenseGroupDescEudic        interface{} //
	SenseGroup                 interface{} //
	SenseGroup1                interface{} //
	SenseGroup2                interface{} //
	SenseGroup2Desc            interface{} //
	SimilarWordSpelling        interface{} // 形近区分
	SynonymGroup               interface{} // 近义区分所属词组
	SynonymGroupDesc           interface{} // 近义区分所属词描述
	Antonym                    interface{} //
	FirstMeetingDate           interface{} //
	FamiliarityRead            interface{} //
	FamiliarityListen          interface{} //
	FamiliarityWrite           interface{} //
	FamiliaritySpeak           interface{} //
	Write                      interface{} // 写作时用到的组合
	Speak                      interface{} // 口语时用到的组合
	PrimaryAssociation         interface{} // 首要联想
	CommonCollection           interface{} //
	Sentences                  interface{} // 组句
	Root                       interface{} // 含义或者已经不是单词型的词根
	RootExchange               interface{} // 单词词性变化后的变形所属于的词根分组
	Affix                      interface{} // 词缀及解释
	Suffix                     interface{} //
	PrimaryInSenseGroup        interface{} // 在意群里是领头羊的地位，根节点。格式：0,1,2 表示在三个意群里都是根节点
}

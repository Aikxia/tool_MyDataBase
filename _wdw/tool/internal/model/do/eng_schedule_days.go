// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// EngScheduleDays is the golang structure of table schedule_days for DAO operations like Where/Data.
type EngScheduleDays struct {
	g.Meta            `orm:"table:schedule_days, do:true"`
	Id                interface{} //
	LinkDate          interface{} //
	Day1              interface{} //
	Day2              interface{} //
	Day3              interface{} //
	Day5              interface{} //
	Day8              interface{} //
	Day13             interface{} //
	Day21             interface{} //
	Words             interface{} //
	FlashAssociation  interface{} // 背单词时联想到的中文含义但是就是想不起来对应的英文
	Sentences         interface{} // 方便记忆这些词的组句,a_=article
	ASourceAndWords   interface{} // 列举出所有单词的sql
	AWordAndSentences interface{} // 词汇分类相关自此开始
	AWordDictation    interface{} // 需要听写的有句子的单词
	SWordsSql         interface{} // 词汇原始记录sql,s_=sort
	SAssociation      interface{} // 联想的具体内容
	SWordDictation    interface{} //
	WordsSql          interface{} // 汇总不重复的词语sql
	OutRangeWords     interface{} //
	SourceAndContents interface{} // 出处和记录汇总
}

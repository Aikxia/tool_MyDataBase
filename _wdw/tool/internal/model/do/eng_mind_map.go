// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// EngMindMap is the golang structure of table mind_map for DAO operations like Where/Data.
type EngMindMap struct {
	g.Meta            `orm:"table:mind_map, do:true"`
	Id                interface{} //
	ChineseExpression interface{} // 中文表达
	Collections       interface{} // 组词
	Words             interface{} // 句子或组词中需要注意的单词
	Association       interface{} // 联想
	Sentences         interface{} // 句子
	Grammer           interface{} // 1=需要注意语法
	Imitation         interface{} // 举一反三
	Familiarity       interface{} // 熟悉度
	SenseGroup        interface{} //
	SenseGroup1       interface{} //
	SenseGroup2       interface{} //
	SenseGroup2Desc   interface{} //
	FirstMeetingDate  interface{} //
}

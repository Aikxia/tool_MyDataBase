// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// EngSpeak is the golang structure of table speak for DAO operations like Where/Data.
type EngSpeak struct {
	g.Meta       `orm:"table:speak, do:true"`
	Id           interface{} //
	Conversation interface{} //
	Accumulation interface{} // 知识点积累
	MyExpression interface{} // 想到但是表达不出来的话
	Sentence     interface{} // 做题遇到的有价值句子
	Familiarity  interface{} //
	Tag          interface{} //
	Tag1         interface{} //
	PieceTableId interface{} // 对应peice的id
}

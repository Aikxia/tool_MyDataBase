// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// EngListen is the golang structure of table listen for DAO operations like Where/Data.
type EngListen struct {
	g.Meta            `orm:"table:listen, do:true"`
	Id                interface{} //
	Sentences         interface{} //
	Linking           interface{} // 连读
	Weakening         interface{} // 弱读
	Contraction       interface{} // 缩读
	Stress            interface{} // 重音
	ErrToOtherWords   interface{} // 听成的其他单词
	FamiliarityListen interface{} //
	FirstMeetingDate  interface{} //
	Topic             interface{} //
	Link              interface{} // 网络链接
}

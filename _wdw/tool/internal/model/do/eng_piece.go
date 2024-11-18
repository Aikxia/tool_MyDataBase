// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// EngPiece is the golang structure of table piece for DAO operations like Where/Data.
type EngPiece struct {
	g.Meta               `orm:"table:piece, do:true"`
	Id                   interface{} //
	Level                interface{} // 难度等级
	FirstMeetingDate     interface{} //
	Source               interface{} // 来源
	Source1              interface{} // 来源1
	Content              interface{} // 内容，听力文章的总结
	Link                 interface{} // 网络链接
	Topic                interface{} //
	Type                 interface{} // 1=是听力相关 2=阅读完整文章
	MainIdeaAndShorthand interface{} // 主旨和速记
}

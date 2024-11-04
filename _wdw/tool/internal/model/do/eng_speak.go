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
	Familiarity  interface{} //
	Tag          interface{} //
	Tag1         interface{} //
	PeiceTableId interface{} // 对应peice的id
}

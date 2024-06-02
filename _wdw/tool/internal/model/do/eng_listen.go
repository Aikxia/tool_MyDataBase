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
	Linking           interface{} //
	Weakening         interface{} //
	Contraction       interface{} //
	Stress            interface{} //
	ErrToOtherWords   interface{} //
	FamiliarityListen interface{} //
	FirstMeetingDate  interface{} //
	Topic             interface{} //
}

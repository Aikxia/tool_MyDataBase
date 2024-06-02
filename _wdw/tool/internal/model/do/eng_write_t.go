// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// EngWriteT is the golang structure of table write_t for DAO operations like Where/Data.
type EngWriteT struct {
	g.Meta            `orm:"table:write_t, do:true"`
	Id                interface{} //
	Word              interface{} //
	Collections       interface{} //
	Sentences         interface{} //
	Linking           interface{} //
	Weakening         interface{} //
	Contraction       interface{} //
	Stress            interface{} //
	ErrToOtherWords   interface{} //
	FamiliarityListen interface{} //
	FirstMeetingDate  interface{} //
	Tag               interface{} //
}

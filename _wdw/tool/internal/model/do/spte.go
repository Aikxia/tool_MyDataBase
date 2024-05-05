// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// Spte is the golang structure of table pte for DAO operations like Where/Data.
type Spte struct {
	g.Meta            `orm:"table:pte, do:true"`
	Id                interface{} //
	Sentences         interface{} //
	Linking           interface{} //
	Weakening         interface{} //
	Contraction       interface{} //
	Stress            interface{} //
	ErrToOtherWords   interface{} //
	FamiliarityListen interface{} //
	FirstMeetingDate  interface{} //
}

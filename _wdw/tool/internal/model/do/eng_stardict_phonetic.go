// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// EngStardictPhonetic is the golang structure of table stardict_phonetic for DAO operations like Where/Data.
type EngStardictPhonetic struct {
	g.Meta   `orm:"table:stardict_phonetic, do:true"`
	Id       interface{} //
	Word     interface{} //
	Phonetic interface{} // stadict最原始的音标，部分被我用网上查出来的覆盖了
}

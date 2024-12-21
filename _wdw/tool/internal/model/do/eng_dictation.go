// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// EngDictation is the golang structure of table dictation for DAO operations like Where/Data.
type EngDictation struct {
	g.Meta    `orm:"table:dictation, do:true"`
	StartTime interface{} //
	Range     interface{} // 听写范围
	Right     interface{} //
	Err       interface{} //
	Zql       interface{} // 正确率
}

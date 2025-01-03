// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// EngArticle is the golang structure of table article for DAO operations like Where/Data.
type EngArticle struct {
	g.Meta           `orm:"table:article, do:true"`
	Id               interface{} //
	Date             interface{} //
	SourceAndWords   interface{} // 列举出所有单词的sql
	WordAndSentences interface{} // 出处
}

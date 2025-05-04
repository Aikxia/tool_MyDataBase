// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// EngTbWords is the golang structure of table tb_words for DAO operations like Where/Data.
type EngTbWords struct {
	g.Meta          `orm:"table:tb_words, do:true"`
	Id              interface{} //
	Word            interface{} // 单词
	EnPronunciation interface{} // 英式发音
	UsPronunciation interface{} // 美式发音
	Desc            interface{} // 解释
}

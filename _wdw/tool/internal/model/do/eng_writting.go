// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// EngWritting is the golang structure of table writting for DAO operations like Where/Data.
type EngWritting struct {
	g.Meta                 `orm:"table:writting, do:true"`
	Id                     interface{} //
	Word                   interface{} // 句子或组词中需要注意的单词
	Collections            interface{} // 组词
	Sentences              interface{} // 句子
	Grammer                interface{} // 1=需要注意语法
	Translation            interface{} // 需要注意含义
	Note                   interface{} //
	SynonymousSubstitution interface{} // 同义替换
	Idiom                  interface{} // 成语，俗语
	Imitation              interface{} // 举一反三
	Familiarity            interface{} // 熟悉度
	Tag                    interface{} //
	PieceTableId           interface{} // 对应peice的id
	WordsSetAndParagraph   interface{} // 一组词以及根据他生成的段落
}

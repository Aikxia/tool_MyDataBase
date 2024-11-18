// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// EngListen is the golang structure of table listen for DAO operations like Where/Data.
type EngListen struct {
	g.Meta                     `orm:"table:listen, do:true"`
	Id                         interface{} //
	FiratSentences             interface{} // 最开始听出的句子
	CorrectSentences           interface{} // 正确真正的句子
	FirstAndCorrectCollections interface{} //
	ErrToOtherWords            interface{} // 听成的其他单词
	Note                       interface{} // 笔记，记录改句的问题
	Translation                interface{} // 不懂中文意思
	Linking                    interface{} // 连读
	Weakening                  interface{} // 弱读
	Contraction                interface{} // 缩读
	Stress                     interface{} // 重音
	Repeat                     interface{} // 需要我反复读提高熟练度
	FamiliarityListen          interface{} //
	WrongMean                  interface{} // 1=会错意了
	NewWords                   interface{} // 生词
	PieceTableId               interface{} // 对应peice的id
	Source1                    interface{} // 更细的来源比如视频的时间戳
	LinkWhenListen             interface{} // 做听力时可以从这些方面联想
	RetellAndContrast          interface{} // 复述并对比
}

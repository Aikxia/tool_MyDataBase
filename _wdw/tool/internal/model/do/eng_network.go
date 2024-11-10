// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// EngNetwork is the golang structure of table network for DAO operations like Where/Data.
type EngNetwork struct {
	g.Meta           `orm:"table:network, do:true"`
	Id               interface{} //
	Idea             interface{} // 单词或中文知识点
	Inputs           interface{} //
	Group            interface{} //
	Distinction      interface{} //
	Group1           interface{} //
	Distinction1     interface{} //
	Group2           interface{} //
	Distinction2     interface{} //
	OtherGroup       interface{} //
	OtherDistinction interface{} //
	SimilarPhonetic  interface{} // 发音一样或者很接近的词
	SimilarSpelling  interface{} // 形近区分
	Synonym          interface{} // 近义以及区分
	Collections      interface{} // 组词
	Association      interface{} // 联想，连接旧知识点
	Output           interface{} // 输出
	CompressAndTeach interface{} // 压缩知识点, 教别人这个知识点时我会说
	TransInENG       interface{} // 自己用英语描述这个知识点
	Summary          interface{} // 总结
	Forecast         interface{} // 预测会在哪里出错,比如是发音还是语法
	Custom           interface{} // 符合习俗和习惯
	Netspeak         interface{} // 网络用语
	FirstMeetingDate interface{} //
	QA               interface{} // 提问和找到的答案
	Other            interface{} //
	Level            interface{} // 级别数字越小越花时间了解
}

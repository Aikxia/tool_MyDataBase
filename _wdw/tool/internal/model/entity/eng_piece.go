// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// EngPiece is the golang structure for table eng_piece.
type EngPiece struct {
	Id                   int    `json:"id"                      orm:"id"                   ` //
	Level                int    `json:"level"                   orm:"level"                ` // 难度等级
	FirstMeetingDate     string `json:"first_meeting_date"      orm:"first_meeting_date"   ` //
	Source               string `json:"source"                  orm:"source"               ` // 来源
	Source1              string `json:"source_1"                orm:"source1"              ` // 来源1
	Content              string `json:"content"                 orm:"content"              ` // 内容，听力文章的总结
	Link                 string `json:"link"                    orm:"link"                 ` // 网络链接
	Topic                string `json:"topic"                   orm:"topic"                ` //
	Type                 int    `json:"type"                    orm:"type"                 ` // 1=是听力相关 2=阅读完整文章
	MainIdeaAndShorthand string `json:"main_idea_and_shorthand" orm:"mainIdeaAndShorthand" ` // 主旨和速记
}

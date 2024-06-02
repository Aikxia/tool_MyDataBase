// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// EngWriteT is the golang structure for table eng_write_t.
type EngWriteT struct {
	Id                int    `json:"id"                 orm:"id"                 ` //
	Word              string `json:"word"               orm:"word"               ` //
	Collections       string `json:"collections"        orm:"collections"        ` //
	Sentences         string `json:"sentences"          orm:"sentences"          ` //
	Linking           string `json:"linking"            orm:"linking"            ` //
	Weakening         string `json:"weakening"          orm:"weakening"          ` //
	Contraction       string `json:"contraction"        orm:"contraction"        ` //
	Stress            string `json:"stress"             orm:"stress"             ` //
	ErrToOtherWords   string `json:"err_to_other_words" orm:"err_to_other_words" ` //
	FamiliarityListen int    `json:"familiarity_listen" orm:"familiarity_listen" ` //
	FirstMeetingDate  string `json:"first_meeting_date" orm:"first_meeting_date" ` //
	Tag               string `json:"tag"                orm:"tag"                ` //
}

// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// EngListen is the golang structure for table eng_listen.
type EngListen struct {
	Id                int    `json:"id"                 orm:"id"                 ` //
	Sentences         string `json:"sentences"          orm:"sentences"          ` //
	Linking           string `json:"linking"            orm:"linking"            ` //
	Weakening         string `json:"weakening"          orm:"weakening"          ` //
	Contraction       string `json:"contraction"        orm:"contraction"        ` //
	Stress            string `json:"stress"             orm:"stress"             ` //
	ErrToOtherWords   string `json:"err_to_other_words" orm:"err_to_other_words" ` //
	FamiliarityListen int    `json:"familiarity_listen" orm:"familiarity_listen" ` //
	FirstMeetingDate  string `json:"first_meeting_date" orm:"first_meeting_date" ` //
	Topic             string `json:"topic"              orm:"topic"              ` //
}

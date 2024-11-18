// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// EngListen is the golang structure for table eng_listen.
type EngListen struct {
	Id                         int    `json:"id"                            orm:"id"                         ` //
	FiratSentences             string `json:"firat_sentences"               orm:"firatSentences"             ` // 最开始听出的句子
	CorrectSentences           string `json:"correct_sentences"             orm:"correctSentences"           ` // 正确真正的句子
	FirstAndCorrectCollections string `json:"first_and_correct_collections" orm:"firstAndCorrectCollections" ` //
	ErrToOtherWords            string `json:"err_to_other_words"            orm:"err_to_other_words"         ` // 听成的其他单词
	Note                       string `json:"note"                          orm:"note"                       ` // 笔记，记录改句的问题
	Translation                string `json:"translation"                   orm:"translation"                ` // 不懂中文意思
	Linking                    string `json:"linking"                       orm:"linking"                    ` // 连读
	Weakening                  string `json:"weakening"                     orm:"weakening"                  ` // 弱读
	Contraction                string `json:"contraction"                   orm:"contraction"                ` // 缩读
	Stress                     string `json:"stress"                        orm:"stress"                     ` // 重音
	Repeat                     int    `json:"repeat"                        orm:"repeat"                     ` // 需要我反复读提高熟练度
	FamiliarityListen          int    `json:"familiarity_listen"            orm:"familiarity_listen"         ` //
	WrongMean                  int    `json:"wrong_mean"                    orm:"wrongMean"                  ` // 1=会错意了
	NewWords                   string `json:"new_words"                     orm:"newWords"                   ` // 生词
	PieceTableId               int    `json:"piece_table_id"                orm:"pieceTableId"               ` // 对应peice的id
	Source1                    string `json:"source_1"                      orm:"source1"                    ` // 更细的来源比如视频的时间戳
	LinkWhenListen             string `json:"link_when_listen"              orm:"linkWhenListen"             ` // 做听力时可以从这些方面联想
	RetellAndContrast          string `json:"retell_and_contrast"           orm:"retellAndContrast"          ` // 复述并对比
}

// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// EngListen is the golang structure for table eng_listen.
type EngListen struct {
	Id                         int    `json:"id"                            orm:"id"                         ` //
	Source1                    string `json:"source_1"                      orm:"source1"                    ` // 更细的来源比如视频的时间戳
	FiratSentences             string `json:"firat_sentences"               orm:"firatSentences"             ` // 最开始听出的句子
	CorrectSentences           string `json:"correct_sentences"             orm:"correctSentences"           ` // 正确真正的句子
	FirstAndCorrectCollections string `json:"first_and_correct_collections" orm:"firstAndCorrectCollections" ` //
	Trans                      string `json:"trans"                         orm:"trans"                      ` // 不懂中文意思
	Note                       string `json:"note"                          orm:"note"                       ` // 笔记记录听写，读法，选项总结等
	NewWords                   string `json:"new_words"                     orm:"newWords"                   ` // 生词
	Collections                string `json:"collections"                   orm:"collections"                ` // 组词
	Err2Others                 string `json:"err_2_others"                  orm:"err2others"                 ` // 听成的其他单词
	Weakening                  string `json:"weakening"                     orm:"weakening"                  ` // 弱读
	Rewrite                    string `json:"rewrite"                       orm:"rewrite"                    ` // 改写
	GeneralConj                string `json:"general_conj"                  orm:"generalConj"                ` // 总结听不出来的连词
	Stress                     string `json:"stress"                        orm:"stress"                     ` // 重音
	Repeat                     int    `json:"repeat"                        orm:"repeat"                     ` // 需要我反复读提高熟练度
	FamiliarityListen          int    `json:"familiarity_listen"            orm:"familiarity_listen"         ` //
	WrongMean                  int    `json:"wrong_mean"                    orm:"wrongMean"                  ` // 1=会错意了
	PieceTableId               int    `json:"piece_table_id"                orm:"pieceTableId"               ` // 对应peice的id
	LinkWhenListen             string `json:"link_when_listen"              orm:"linkWhenListen"             ` // 做听力时可以从这些方面联想
	RetellAndContrast          string `json:"retell_and_contrast"           orm:"retellAndContrast"          ` // 复述并对比
}

// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// EngWritting is the golang structure for table eng_writting.
type EngWritting struct {
	Id                     int    `json:"id"                      orm:"id"                     ` //
	Word                   string `json:"word"                    orm:"word"                   ` // 句子或组词中需要注意的单词
	Collections            string `json:"collections"             orm:"collections"            ` // 组词
	Sentences              string `json:"sentences"               orm:"sentences"              ` // 句子
	Grammer                string `json:"grammer"                 orm:"grammer"                ` // 1=需要注意语法
	Translation            string `json:"translation"             orm:"translation"            ` // 需要注意含义
	Note                   string `json:"note"                    orm:"note"                   ` //
	SynonymousSubstitution string `json:"synonymous_substitution" orm:"synonymousSubstitution" ` // 同义替换
	Idiom                  string `json:"idiom"                   orm:"idiom"                  ` // 成语，俗语
	Imitation              string `json:"imitation"               orm:"imitation"              ` // 举一反三
	Familiarity            int    `json:"familiarity"             orm:"familiarity"            ` // 熟悉度
	Tag                    string `json:"tag"                     orm:"tag"                    ` //
	PieceTableId           int    `json:"piece_table_id"          orm:"pieceTableId"           ` // 对应peice的id
	WordsSetAndParagraph   string `json:"words_set_and_paragraph" orm:"wordsSetAndParagraph"   ` // 一组词以及根据他生成的段落
}

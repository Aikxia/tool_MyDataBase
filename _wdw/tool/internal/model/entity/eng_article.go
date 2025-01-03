// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// EngArticle is the golang structure for table eng_article.
type EngArticle struct {
	Id               int    `json:"id"                 orm:"id"               ` //
	Date             string `json:"date"               orm:"date"             ` //
	SourceAndWords   string `json:"source_and_words"   orm:"sourceAndWords"   ` // 列举出所有单词的sql
	WordAndSentences string `json:"word_and_sentences" orm:"wordAndSentences" ` // 出处
}

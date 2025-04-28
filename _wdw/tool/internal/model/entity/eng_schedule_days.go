// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// EngScheduleDays is the golang structure for table eng_schedule_days.
type EngScheduleDays struct {
	Id                int    `json:"id"                   orm:"id"                 ` //
	LinkDate          string `json:"link_date"            orm:"link_date"          ` //
	Day1              string `json:"day_1"                orm:"day1"               ` //
	Day2              string `json:"day_2"                orm:"day2"               ` //
	Day3              string `json:"day_3"                orm:"day3"               ` //
	Day5              string `json:"day_5"                orm:"day5"               ` //
	Day8              string `json:"day_8"                orm:"day8"               ` //
	Day13             string `json:"day_13"               orm:"day13"              ` //
	Day21             string `json:"day_21"               orm:"day21"              ` //
	Words             string `json:"words"                orm:"words"              ` //
	FlashAssociation  string `json:"flash_association"    orm:"flashAssociation"   ` // 背单词时联想到的中文含义但是就是想不起来对应的英文
	Sentences         string `json:"sentences"            orm:"sentences"          ` // 方便记忆这些词的组句,a_=article
	ASourceAndWords   string `json:"a_source_and_words"   orm:"a_sourceAndWords"   ` // 列举出所有单词的sql
	AWordAndSentences string `json:"a_word_and_sentences" orm:"a_wordAndSentences" ` // 词汇分类相关自此开始
	AWordDictation    string `json:"a_word_dictation"     orm:"a_wordDictation"    ` // 需要听写的有句子的单词
	SWordsSql         string `json:"s_words_sql"          orm:"s_wordsSql"         ` // 词汇原始记录sql,s_=sort
	SAssociation      string `json:"s_association"        orm:"s_association"      ` // 联想的具体内容
	SWordDictation    string `json:"s_word_dictation"     orm:"s_wordDictation"    ` //
	WordsSql          string `json:"words_sql"            orm:"wordsSql"           ` // 汇总不重复的词语sql
	OutRangeWords     string `json:"out_range_words"      orm:"outRangeWords"      ` //
	SourceAndContents string `json:"source_and_contents"  orm:"sourceAndContents"  ` // 出处和记录汇总
}

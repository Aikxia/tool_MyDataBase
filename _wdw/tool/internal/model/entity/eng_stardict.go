// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// EngStardict is the golang structure for table eng_stardict.
type EngStardict struct {
	Id                         int    `json:"id"                            orm:"id"                           ` //
	Word                       string `json:"word"                          orm:"word"                         ` //
	Sw                         string `json:"sw"                            orm:"sw"                           ` //
	Phonetic                   string `json:"phonetic"                      orm:"phonetic"                     ` //
	PhoneticSimilar            string `json:"phonetic_similar"              orm:"phonetic_similar"             ` // 发音一样或者很接近的词
	Definition                 string `json:"definition"                    orm:"definition"                   ` //
	Translation                string `json:"translation"                   orm:"translation"                  ` //
	OtherTrans                 string `json:"other_trans"                   orm:"other_trans"                  ` //
	TranslationMyselfInChinese string `json:"translation_myself_in_chinese" orm:"translation_myself_inChinese" ` //
	TranslationMyselfInEnglish string `json:"translation_myself_in_english" orm:"translation_myself_inEnglish" ` //
	Pos                        string `json:"pos"                           orm:"pos"                          ` //
	Collins                    int    `json:"collins"                       orm:"collins"                      ` //
	Oxford                     int    `json:"oxford"                        orm:"oxford"                       ` //
	Tag                        string `json:"tag"                           orm:"tag"                          ` //
	Bnc                        int    `json:"bnc"                           orm:"bnc"                          ` //
	Frq                        int    `json:"frq"                           orm:"frq"                          ` //
	Exchange                   string `json:"exchange"                      orm:"exchange"                     ` //
	Detail                     string `json:"detail"                        orm:"detail"                       ` //
	Audio                      string `json:"audio"                         orm:"audio"                        ` //
	SenseGroupEudic            string `json:"sense_group_eudic"             orm:"sense_group_eudic"            ` //
	SenseGroupDescEudic        string `json:"sense_group_desc_eudic"        orm:"sense_group_desc_eudic"       ` //
	SenseGroup                 string `json:"sense_group"                   orm:"sense_group"                  ` //
	SenseGroup1                string `json:"sense_group_1"                 orm:"sense_group_1"                ` //
	SenseGroup2                string `json:"sense_group_2"                 orm:"sense_group_2"                ` //
	SenseGroup2Desc            string `json:"sense_group_2_desc"            orm:"sense_group_2_desc"           ` //
	SimilarWordSpelling        string `json:"similar_word_spelling"         orm:"similar_word_spelling"        ` // 形近区分
	SynonymGroup               string `json:"synonym_group"                 orm:"synonym_group"                ` // 近义区分所属词组
	SynonymGroupDesc           string `json:"synonym_group_desc"            orm:"synonym_group_desc"           ` // 近义区分所属词描述
	Antonym                    string `json:"antonym"                       orm:"antonym"                      ` //
	FirstMeetingDate           string `json:"first_meeting_date"            orm:"first_meeting_date"           ` //
	FamiliarityRead            int    `json:"familiarity_read"              orm:"familiarity_read"             ` //
	FamiliarityListen          int    `json:"familiarity_listen"            orm:"familiarity_listen"           ` //
	FamiliarityWrite           int    `json:"familiarity_write"             orm:"familiarity_write"            ` //
	FamiliaritySpeak           int    `json:"familiarity_speak"             orm:"familiarity_speak"            ` //
	Write                      string `json:"write"                         orm:"write"                        ` // 写作时用到的组合
	Speak                      string `json:"speak"                         orm:"speak"                        ` // 口语时用到的组合
	PrimaryAssociation         string `json:"primary_association"           orm:"primary_association"          ` // 首要联想
	CommonCollection           string `json:"common_collection"             orm:"common_collection"            ` //
	Sentences                  string `json:"sentences"                     orm:"sentences"                    ` // 组句
	Root                       string `json:"root"                          orm:"root"                         ` // 含义或者已经不是单词型的词根
	RootExchange               string `json:"root_exchange"                 orm:"root_exchange"                ` // 单词词性变化后的变形所属于的词根分组
	Affix                      string `json:"affix"                         orm:"affix"                        ` // 词缀及解释
	Suffix                     string `json:"suffix"                        orm:"suffix"                       ` //
	PrimaryInSenseGroup        string `json:"primary_in_sense_group"        orm:"primary_in_sense_group"       ` // 在意群里是领头羊的地位，根节点。格式：0,1,2 表示在三个意群里都是根节点
}

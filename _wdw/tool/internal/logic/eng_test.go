package logic

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
	"tool/internal/dao"
	"tool/internal/model/do"
	"tool/internal/model/entity"

	"github.com/360EntSecGroup-Skylar/excelize"
	"github.com/gogf/gf/container/gset"
	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	"github.com/gogf/gf/util/gconv"
	"github.com/gogf/gf/v2/os/gtime"
)

var (
	days_to_add []int  = []int{1, 2, 3, 5, 8, 13, 21}
	PIECE       string = "PIECE"
)

const (
	SetPreffex = "SET @my_list = '"
	SetSuffex  = "';"
)

func Test_将欧路词典意群存入数据库(t *testing.T) {
	str := `
external 指与其他物体分离或没有关系的外部，不涉及内容，只说明全然是外部的。
exterior 强调位于事物的外表以上，但仍是该事物的一部分，较正式。
outer 主要提离开中心或内部较远的，或指比较在外的。
outside 指超出某种界限之外的。
outward 多指空间关系或方向上向外的。
`
	isCheckFreq := false

	arr := strings.Split(str, "\n")
	for i := 0; i < len(arr); i++ {
		if arr[i] == "" {
			arr = append(arr[:i], arr[i+1:]...)
			i--
		}
	}

	groups := `描述形容,,外部的`
	arrG := strings.Split(groups, ",")

	for _, v := range arr {
		v1 := strings.Split(v, " ")
		s := &entity.EngStardict{}
		dao.EngStardict.Ctx(context.Background()).Where(dao.EngStardict.Columns().Word, v1[0]).Scan(&s)
		if s == nil {
			println("找不到单词", v)
			continue
		}
		// if s.SenseGroupEudic != "" && s.SenseGroupEudic != arrG[2] {
		// 	s.SenseGroupEudic = s.SenseGroupEudic + "#" + arrG[2]
		// } else {
		// 	s.SenseGroupEudic = arrG[2]
		// }
		// if s.SenseGroupDescEudic != "" && s.SenseGroupDescEudic != v1[1] {
		// 	s.SenseGroupDescEudic = s.SenseGroupDescEudic + "#\n" + v1[1]
		// } else {
		// 	s.SenseGroupDescEudic = v1[1]
		// }
		if isCheckFreq && s.Frq > 12000 {
			continue
		}
		if s.SenseGroup == "" {
			s.SenseGroup = arrG[0]
		}
		if s.SenseGroup1 == "" {
			s.SenseGroup1 = arrG[1]
		}
		if s.SenseGroup2 != "" && s.SenseGroup2 != arrG[2] {
			s.SenseGroup2 = s.SenseGroup2 + "#\n" + arrG[2]
		} else {
			s.SenseGroup2 = arrG[2]
		}
		if s.SenseGroup2Desc != "" && s.SenseGroup2Desc != v1[1] {
			s.SenseGroup2Desc = s.SenseGroup2Desc + "#\n" + v1[1]
		} else {
			s.SenseGroup2Desc = v1[1]
		}
		_, err := dao.EngStardict.Ctx(context.Background()).Where(dao.EngStardict.Columns().Word, v1[0]).Update(do.EngStardict{
			SenseGroup:      s.SenseGroup,
			SenseGroup1:     s.SenseGroup1,
			SenseGroup2:     s.SenseGroup2,
			SenseGroup2Desc: s.SenseGroup2Desc,
		})
		if err != nil {
			fmt.Printf("err: %v\n", err)
		}

	}

}

func Test_生成意群json文件(t *testing.T) {

	// 创建一个嵌套的 map 数据结构
	data := make(map[string]map[string][]string)

	//3个意群都不为空的
	var results []*entity.EngStardict
	dao.EngStardict.Ctx(context.Background()).WhereNotNull(dao.EngStardict.Columns().SenseGroup).Fields("DISTINCT senseGroup").Scan(&results)
	for _, v := range results {
		data[v.SenseGroup] = make(map[string][]string)
		var results1 []*entity.EngStardict
		dao.EngStardict.Ctx(context.Background()).Where(dao.EngStardict.Columns().SenseGroup, v.SenseGroup).Fields("DISTINCT senseGroup1,senseGroup2,senseGroup").Scan(&results1)
		for _, v1 := range results1 {
			var results2 []*entity.EngStardict
			dao.EngStardict.Ctx(context.Background()).Where(do.EngStardict{SenseGroup: v1.SenseGroup, SenseGroup1: v1.SenseGroup1}).WhereNotNull(dao.EngStardict.Columns().SenseGroup2).
				Fields("DISTINCT senseGroup2").Scan(&results2)
			res := []string{}
			for _, v2 := range results2 {
				res = append(res, v2.SenseGroup2)
			}
			data[v.SenseGroup][v1.SenseGroup1] = res
		}
	}

	//

	var err error
	jsonData, err := json.MarshalIndent(data, "", "  ")
	file, err := os.Create("意群.json")
	defer file.Close()
	_, err = file.Write(jsonData)
	_ = err
}

func GetEngScheduleDays(dateStr string) (res entity.EngScheduleDays) {
	today := time.Time{}
	if dateStr != "" {
		today, _ = time.Parse("2006-01-02", dateStr)
	} else {
		today = time.Now()
		year, month, day := today.Date()
		dateStr = fmt.Sprintf("%d-%02d-%02d", year, int(month), day)
	}

	allDays := []string{dateStr}
	for _, days := range days_to_add {
		days -= 1
		newDate := today.AddDate(0, 0, days)
		newDateStr := newDate.Format("2006-01-02")
		allDays = append(allDays, newDateStr)
	}

	res = entity.EngScheduleDays{
		LinkDate: allDays[0],
		Day1:     allDays[1],
		Day2:     allDays[2],
		Day3:     allDays[3],
		Day5:     allDays[4],
		Day8:     allDays[5],
		Day13:    allDays[6],
		Day21:    allDays[7],
	}
	return
}

func Test_插入从今天起的记忆曲线日历(t *testing.T) {
	d := GetEngScheduleDays("")
	d.Words = `correspond,sideways,footprint,overwork,assort`

	dao.EngScheduleDays.Ctx(context.Background()).Insert(d)
}

func Test_生成今日单词heidisql数据查询语句(t *testing.T) {
	date_str := ""
	date_str = time.Now().Format("2006-01-02")
	// date_str = "2024-08-01"
	var results []*entity.EngScheduleDays
	dao.EngScheduleDays.Ctx(context.Background()).WhereGTE(dao.EngScheduleDays.Columns().Day21, date_str).Scan(&results)
	words, eudic, group2 := []string{}, gset.New(), gset.New()
	pieceDays := []string{}
	for _, v := range results {
		// if v.Day1 == date_str || v.Day2 == date_str || v.Day3 == date_str || v.Day5 == date_str || v.Day8 == date_str {
		if v.Day1 == date_str || v.Day3 == date_str || v.Day8 == date_str { //简化复习因为都会忘
			if v.Words != PIECE {
				words = append(words, v.Words)
			} else {
				pieceDays = append(pieceDays, v.LinkDate)
			}
		}
	}
	wordsStr := strings.Join(words, ",")
	words = strings.Split(wordsStr, ",")
	//今日词汇
	println(SetPreffex + wordsStr + SetSuffex)
	s := []entity.EngStardict{}
	dao.EngStardict.Ctx(context.Background()).WhereIn(dao.EngStardict.Columns().Sw, words).Scan(&s)
	for _, v := range s {
		if v.SenseGroupEudic != "" {
			eudic.Add(v.SenseGroupEudic)
		}
		if v.SenseGroup2 != "" {
			group2.Add(v.SenseGroup2)
		}
	}
	s, words = []entity.EngStardict{}, []string{}
	dao.EngStardict.Ctx(context.Background()).WhereIn(dao.EngStardict.Columns().SenseGroupEudic, eudic.Slice()).Scan(&s)
	for _, v := range s {
		words = append(words, v.Sw)
	}
	//欧陆意群
	// println(SetPreffex+strings.Join(words, ",")+SetSuffex)
	s, words = []entity.EngStardict{}, []string{}
	dao.EngStardict.Ctx(context.Background()).WhereIn(dao.EngStardict.Columns().SenseGroup2, group2.Slice()).Scan(&s)
	for _, v := range s {
		words = append(words, v.Sw)
	}
	//SenseGroup2
	println(SetPreffex + strings.Join(words, ",") + SetSuffex)

	//听力，写作，读
	pieceTableIds := []string{}
	EngPiece := []*entity.EngPiece{}
	dao.EngPiece.Ctx(context.Background()).WhereIn(dao.EngPiece.Columns().FirstMeetingDate, pieceDays).Scan(&EngPiece)
	for _, v := range EngPiece {
		pieceTableIds = append(pieceTableIds, gconv.String(v.Id))
	}
	pieceTableIds1 := strings.Join(pieceTableIds, ",")

	if len(pieceTableIds) > 0 {
		println(fmt.Sprintf(`	
		select * FROM 
		listen
		-- writting
		-- reading
		-- speak 
		where pieceTableId in (%s);`, pieceTableIds1))
	}

	//network 从first_meeting_date暂时只记忆3天
	networkDays := []string{}
	before3days := gtime.Now().AddDate(0, 0, -3).StartOfDay()
	DistinctDays, _ := dao.EngStardict.Ctx(context.Background()).WhereGT(dao.EngStardict.Columns().CheckEveryday, before3days).Fields(dao.EngStardict.Columns().CheckEveryday).Distinct().All()
	for _, v := range DistinctDays {
		n := entity.EngStardict{}
		gconv.Struct(v, &n)
		networkDays = append(networkDays, "'"+n.CheckEveryday+"'")
	}
	if len(networkDays) > 0 {
		// println("四天内需要每日记忆的单词")
		// 	println(fmt.Sprintf(`
		// 	SELECT
		// 	id,
		// 	word,
		// 	phonetic,
		// 	checkEveryday,
		// 	phoneticSimilar,
		// 	exchange,
		// 	primary_association,
		// 	translation,
		// 	 otherTrans,
		// 	frq,
		// 	senseGroup,
		// 	senseGroup1,
		// 	senseGroup2,
		// 	senseGroup2Desc,
		// 	firstMeetingDate,
		// 	familiarityRead,
		// 	familiarityListen,
		// 	transCN,
		// 	phoneticSimilar,
		// 	  word,
		// 	spellSimilar,
		// 	synonymGroup,
		// 	synonymGroupDesc,
		// 	antonym,
		// 	common_collection,
		// 	sentences,
		// 	root,
		// 	root_exchange,
		// 	affix,
		//    suffix,
		// 	association,
		// 	output,
		// 	compressAndTeach,
		// 	custom,
		//    checkEveryday
		// 	FROM sqlite3.stardict
		// 	WHERE checkEveryday in (%s)
		// 	ORDER BY checkEveryday,frq;`, strings.Join(networkDays, ",")))

		println(fmt.Sprintf(`WHERE checkEveryday in (%s)`, strings.Join(networkDays, ",")))

		DistinctDays, _ = dao.EngNetwork.Ctx(context.Background()).WhereGT(dao.EngNetwork.Columns().FirstMeetDate, before3days).Fields(dao.EngNetwork.Columns().FirstMeetDate).Distinct().All()
		networkDays = []string{}
		for _, v := range DistinctDays {
			n := entity.EngNetwork{}
			gconv.Struct(v, &n)
			networkDays = append(networkDays, "'"+n.FirstMeetDate+"'")
		}
		if len(networkDays) > 0 {
			println(fmt.Sprintf(`
			SELECT  
			*
			FROM network
			WHERE firstMeetDate in (%s)
			ORDER BY firstMeetDate;`, strings.Join(networkDays, ",")))
		}

	}

	//marked words 3 days ago
	markedkDaysWords := []string{}
	yesterday := gtime.Now().AddDate(0, 0, -1).StartOfDay()
	all, _ := dao.EngStardict.Ctx(context.Background()).WhereNotNull(dao.EngStardict.Columns().Mark).WhereGT(dao.EngStardict.Columns().Mark, before3days).WhereNot(dao.EngStardict.Columns().Mark, yesterday).Fields(dao.EngStardict.Columns().Word).All()
	for _, v := range all {
		n := entity.EngStardict{}
		gconv.Struct(v, &n)
		markedkDaysWords = append(markedkDaysWords, n.Word)
	}
	println(SetPreffex + strings.Join(markedkDaysWords, ",") + SetSuffex)

}

func Test_根据piece表生成schedule_days数据(t *testing.T) {
	piece := []entity.EngPiece{}
	dao.EngPiece.Ctx(context.Background()).Scan(&piece)
	for _, v := range piece {
		var s *entity.EngScheduleDays
		dao.EngScheduleDays.Ctx(context.Background()).Where(do.EngScheduleDays{LinkDate: v.FirstMeetingDate, Words: PIECE}).Scan(&s)
		if s == nil {
			dateStr := v.FirstMeetingDate
			today, _ := time.Parse("2006-01-02", dateStr)
			allDays := []string{dateStr}
			for _, days := range days_to_add {
				days -= 1
				newDate := today.AddDate(0, 0, days)
				newDateStr := newDate.Format("2006-01-02")
				allDays = append(allDays, newDateStr)
			}

			dao.EngScheduleDays.Ctx(context.Background()).Insert(
				do.EngScheduleDays{
					LinkDate: allDays[0],
					Day1:     allDays[1],
					Day2:     allDays[2],
					Day3:     allDays[3],
					Day5:     allDays[4],
					Day8:     allDays[5],
					Day13:    allDays[6],
					Day21:    allDays[7],
					Words:    PIECE,
				})
		}

	}

}

// 也就是将这一天的单词按照频率高低打印出来节约只复习高频单词的时间
func Test_根据标记生成顺序单词sql语句(t *testing.T) {
	s, words := []entity.EngStardict{}, []string{}
	d := time.Now().Format("2006-01-02")
	if true {
		d = "2024-11-26"
	}
	dao.EngStardict.Ctx(context.Background()).WhereLike(dao.EngStardict.Columns().FirstMeetingDate, d).Order(dao.EngStardict.Columns().Frq).Scan(&s)
	for _, v := range s {
		words = append(words, v.Word)
	}
	println(len(words))
	println()
	println(SetPreffex + strings.Join(words, ",") + SetSuffex)
}

func Test_批量更新阅读熟练度(t *testing.T) {
	level, words := 4, `abortion, arrest, opponent, coalition, Mexican, numerous, congressional, commission, embrace, refugee, hip, penalty, innocent, protest ,treaty, prior, funeral, prominent,
representation, mere, pale, flee, counselor, pile,sue, assert, mortgage, sanction, discourse, tactic, invasion, virtue, alliance, counseling, salmon, surgeon, essence,,,,,,,,,`
	wordsA := strings.Split(words, ", ")
	for i := 0; i < len(wordsA); i++ {
		w := wordsA[i]
		if strings.Contains(w, "\n") {
			wordsA[i] = ""
			wordsA1 := strings.Split(w, ",\n")
			wordsA = append(wordsA, wordsA1...)
		} else if strings.Contains(w, ",") {
			wordsA[i] = ""
			wordsA1 := strings.Split(w, ",")
			wordsA = append(wordsA, wordsA1...)
		}
	}
	dao.EngStardict.Ctx(context.Background()).WhereIn(dao.EngStardict.Columns().Word, wordsA).Update(do.EngStardict{FamiliarityRead: level})

}

// // 也就是将ScheduleDays里记录的非常熟悉的词的首次遇见时间全部改为"0000-00-00"
// func Test_更新所有双逗号后面的熟悉词汇的首次遇见时间(t *testing.T) {

// 	res, _ := dao.EngScheduleDays.Ctx(context.Background()).All()

// 	all := []string{}
// 	for _, v := range res {
// 		s := entity.EngScheduleDays{}
// 		gconv.Struct(v, &s)
// 		// if strings.Contains(s.Words, "motion") {
// 		// 	break
// 		// }
// 		s.Words = strings.Replace(s.Words, "\n", "", -1)
// 		s.Words = strings.Replace(s.Words, "\r", "", -1)
// 		arr := strings.Split(s.Words, ",,")
// 		if len(arr) >= 2 {
// 			arr1 := strings.Split(arr[1], ",")
// 			all = append(all, arr1...)
// 			if len(arr) > 2 {
// 				fmt.Printf("s.LinkDate: %v\n", s.LinkDate)
// 			}
// 		}
// 	}
// 	dao.EngStardict.Ctx(context.Background()).WhereIn(dao.EngStardict.Columns().Word, all).Update(do.EngStardict{FirstMeetingDate: "0000-00-00"})

// }

func Test_更新构想词的mark时间(t *testing.T) {
	words := `cap,peek,pace,stride,composition,essay,prose,thesis,dissertation,arise,wage,stake,snap,gear,minor,negligible,draft,outline,diagram,plot,sketch,blueprint,yell,roar,spin,rotate,crop,harvest,yield,fence,enclose,barrier,resort,deck,Jew,volume,cable`
	wordsA := strings.Split(words, ", ")
	for i := 0; i < len(wordsA); i++ {
		w := wordsA[i]
		if strings.Contains(w, "\n") {
			wordsA[i] = ""
			wordsA1 := strings.Split(w, ",\n")
			wordsA = append(wordsA, wordsA1...)
		} else if strings.Contains(w, ",") {
			wordsA[i] = ""
			wordsA1 := strings.Split(w, ",")
			wordsA = append(wordsA, wordsA1...)
		}
	}
	dao.EngStardict.Ctx(context.Background()).WhereIn(dao.EngStardict.Columns().Word, wordsA).Update(do.EngStardict{Mark: "2025-01-01"})
}

func genAudio(s []entity.EngStardict) {
	rate, route, filePrimaryAssociation, PrimaryAssociation := "", "../../audio/edge-tts/", "", ""
	// rate = "--rate=+30%" //1.3倍速
	for _, v := range s {
		// if v.Frq > 8000 {
		// 	continue
		// }
		// speaking := "\"" + v.Word + "。" + v.PrimaryAssociation + "\""
		PrimaryAssociation = strings.Replace(v.PrimaryAssociation, "/", " or ", -1)
		PrimaryAssociation = strings.Replace(PrimaryAssociation, "   ", " ", -1)
		PrimaryAssociation = strings.Replace(PrimaryAssociation, "  ", " ", -1)
		speaking := fmt.Sprintf(`%s
		%s`, v.Word, PrimaryAssociation)
		//文件名处理
		PrimaryAssociation = strings.Replace(PrimaryAssociation, "   ", "_", -1)
		PrimaryAssociation = strings.Replace(PrimaryAssociation, "  ", "_", -1)
		PrimaryAssociation = strings.Replace(PrimaryAssociation, " ", "_", -1)
		PrimaryAssociation = strings.Replace(PrimaryAssociation, "?", "", -1)
		filePrimaryAssociation = fmt.Sprintf("%s-%s-%s.mp3", v.Word, PrimaryAssociation, "1")
		fileWord := fmt.Sprintf("%s-%s.mp3", v.Word, "1")
		if PrimaryAssociation != "" && !FindPrimaryAssociationAudio(route, filePrimaryAssociation) {
			cmd := exec.Command("edge-tts-go", "--voice", "en-GB-LibbyNeural", rate, "--text", speaking, "--write-media", route+filePrimaryAssociation)
			err := cmd.Run()
			if err != nil {
				var stderr bytes.Buffer
				cmd.Stderr = &stderr //看到更具体的错误
				fmt.Printf("speaking:%s\n err: %v\n stderr: %v\n", speaking, err, stderr.String())
			}
		}
		if PrimaryAssociation == "" && !FindPrimaryAssociationAudio(route, fileWord) {
			cmd := exec.Command("edge-tts-go", "--voice", "en-GB-LibbyNeural", rate, "--text", speaking, "--write-media", route+fileWord)
			err := cmd.Run()
			if err != nil {
				var stderr bytes.Buffer
				cmd.Stderr = &stderr //看到更具体的错误
				fmt.Printf("speaking:%s\n err: %v\n stderr: %v\n", speaking, err, stderr.String())
			}
		}
	}
}
func Test_批量生成音频(t *testing.T) {
	s := []entity.EngStardict{}
	//有PrimaryAssociation的
	dao.EngStardict.Ctx(context.Background()).WhereNotNull(dao.EngStardict.Columns().PrimaryAssociation).Order(dao.EngStardict.Columns().Frq).Scan(&s)
	genAudio(s)
}

func Test_按照顺序朗读音频(t *testing.T) {
	words := `tape,strip,slip`
	wordsA := strings.Split(words, ", ")
	for i := 0; i < len(wordsA); i++ {
		w := wordsA[i]
		if strings.Contains(w, "\n") {
			wordsA[i] = ""
			wordsA1 := strings.Split(w, ",\n")
			wordsA = append(wordsA, wordsA1...)
		} else if strings.Contains(w, ",") {
			wordsA[i] = ""
			wordsA1 := strings.Split(w, ",")
			wordsA = append(wordsA, wordsA1...)
		}
	}
	for _, v := range wordsA {
		FindAudioAndSpeak("../../audio/edge-tts/", v)
	}
}

func Test_单词excel导入(t *testing.T) {
	file, err := excelize.OpenFile(`D:\STUDY\英语\王定武\词汇表\538考点词.xlsx`)
	if err != nil {
		fmt.Printf("err: %v\n", err)
		return
	}
	SheetMap := file.GetSheetMap()
	for _, v := range SheetMap {
		rows := file.GetRows(v)
		for _, v1 := range rows {
			word := v1[1]
			if word == "" {
				continue
			}
			var EngStardict *entity.EngStardict
			dao.EngStardict.Ctx(context.Background()).Where(dao.EngStardict.Columns().Word, word).Scan(&EngStardict)
			if EngStardict != nil && !strings.Contains(EngStardict.Tag, "538") {
				dao.EngStardict.Ctx(context.Background()).Where(dao.EngStardict.Columns().Id, EngStardict.Id).Update(do.EngStardict{Tag: EngStardict.Tag + " 538"})
			}
		}
	}

}

// 新词都用fst，旧词都用mark标记起始日期，一开始用mark是因为fst可以标记0000-00-00所以不能合并这两个字段,mark还有我已经认真分类过的含义
// 可以处理多个SET @my_list的单词数据并融合起来，筛选出新单词。输出：SWordDictation, wordList, newWords=有换行的听写专用的单词集合，汇总不重复的词语（可能包含范围以外的单词），新单词（可能包含范围以外的单词）
func OperateWordsFromSql(ctx context.Context, sql, today string) (SWordDictation, wordList, newWords string) {
	org := strings.Split(sql, "\n")
	allEngStardict := []entity.EngStardict{}
	for _, v := range org {
		if strings.Contains(v, SetPreffex) {
			s := strings.TrimPrefix(v, SetPreffex)
			s = strings.TrimSuffix(s, "';")
			SWordDictation = s
			for _, v := range strings.Split(s, ",") {
				if v == "" {
					continue
				}
				EngStardict := entity.EngStardict{}
				dao.EngStardict.Ctx(ctx).Where(dao.EngStardict.Columns().Word, v).Scan(&EngStardict)
				allEngStardict = append(allEngStardict, EngStardict)
				if EngStardict.FirstMeetingDate == "" {
					dao.EngStardict.Ctx(ctx).Where(dao.EngStardict.Columns().Word, v).Update(do.EngStardict{FirstMeetingDate: today})
					newWords += (v + ",")
				} else if EngStardict.FirstMeetingDate != today && EngStardict.Mark == "" {
					dao.EngStardict.Ctx(ctx).Where(dao.EngStardict.Columns().Word, v).Update(do.EngStardict{Mark: today})
				}
			}
		}
	}

	//分组处理，不同组通过",,"分隔
	SWordDictation = strings.Replace(SWordDictation, ",,", "\n", -1)
	wordList = strings.Replace(SWordDictation, "\n", ",", -1)

	//音频生成
	return
	genAudio(allEngStardict)

	return
}

func OperateFilteredWords(ctx context.Context, sql, today string) (SWordDictation, wordList, newWords string) {
	allEngStardict := []entity.EngStardict{}
	SWordDictation = sql
	outwords, newWords, _, _ := filteWords(sql)
	for _, v := range strings.Split(newWords, ",") {
		if v == "" {
			continue
		}
		EngStardict := entity.EngStardict{}
		dao.EngStardict.Ctx(ctx).Where(dao.EngStardict.Columns().Word, v).Scan(&EngStardict)
		allEngStardict = append(allEngStardict, EngStardict)
		if EngStardict.FirstMeetingDate == "" {
			dao.EngStardict.Ctx(ctx).Where(dao.EngStardict.Columns().Word, v).Update(do.EngStardict{FirstMeetingDate: today})
		} else if EngStardict.FirstMeetingDate != today && EngStardict.Mark == "" {
			dao.EngStardict.Ctx(ctx).Where(dao.EngStardict.Columns().Word, v).Update(do.EngStardict{Mark: today})
		}
	}
	//分组处理，不同组通过",,"分隔
	SWordDictation = strings.Replace(SWordDictation, ",,", "\n", -1)
	wordList = outwords //不需要汇总可能包含范围以外的单词的不重复的词语，回溯太麻烦了，但是可以记录首次遇见时间是之前日期的词汇

	//音频生成
	return
	genAudio(allEngStardict)

	return
}

func distinctWordsSql(a ...string) (res string) {

	set := gset.NewStrSet()
	for _, v := range a {
		for _, v1 := range strings.Split(v, ",") {
			set.Add(v1)
		}
	}
	res = set.Join(",")
	return
}

func Test_今日的文章处理(t *testing.T) {
	ctx := context.Background()
	today := strings.Split(gtime.Now().String(), " ")[0]
	// today = "2025-01-02"
	d := GetEngScheduleDays(today)
	//文章内的词一定都是范围内的词，或者你认可的词
	ASourceAndWords := `
D:\STUDY\英语\四六级\英语四级历年真题及答案解析（1989-2023年）\英语四级历年真题答案\2013年6月CET4\2013年6月第一套\2013年6月四级考试真题与精析(第1套) - 副本.doc
SET @my_list = 'cultivate,nourish,,commitment,dedication,committed,,sway,tie,divorce,amuse';
	`
	a_wordAndSentences := `
sway
what makes an ideal romantic relationship can be swayed by the society we live in
cultivate
Many societies throughout history and around the world today have cultivated strong pressures to stay married
tie
In those where ties to family and community are strong,
divorce
lifelong marriages can be promoted by practices such as the cultural prohibition of divorce 
commitment
they expect in a romantic partner, they rate highly things like loyalty, commitment and devotion
`

	all := strings.Split(a_wordAndSentences, "\n")
	Word, route, file, sntc := "", "../../audio/articles/", "", ""
	for i := 1; i < len(all)-2; i += 2 {
		Word, sntc = all[i], all[i+1]
		d.AWordDictation += (Word + ",")
		speaking := fmt.Sprintf(`%s
%s`, Word, sntc)
		// 文件名处理
		sntc = strings.Replace(sntc, "   ", "_", -1)
		sntc = strings.Replace(sntc, "  ", "_", -1)
		sntc = strings.Replace(sntc, " ", "_", -1)
		sntc = strings.Replace(sntc, "?", "", -1)
		if len(sntc) > 200 {
			sntc = sntc[:200]
		}
		file = fmt.Sprintf("%s-%s-%s.mp3", Word, "1", sntc) //暂时不生成音频，没啥必要
		if false && !FindPrimaryAssociationAudio(route, file) {
			continue
			var err error
			cmd := exec.Command("edge-tts-go", "--voice", "en-GB-LibbyNeural", "--text", speaking, "--write-media", route+file)
			err = cmd.Run()
			// fmt.Printf("cmd: %v\n", cmd)
			if err != nil {
				var stderr bytes.Buffer
				cmd.Stderr = &stderr //看到更具体的错误
				fmt.Printf("speaking:%s\n err: %v\n stderr: %v\n", speaking, err, stderr.String())
			}
		}
	}

	//汇总
	_, distinctList, newWords := OperateWordsFromSql(ctx, ASourceAndWords, today)
	d.AWordDictation = strings.TrimRight(d.AWordDictation, ",")
	var EngScheduleDays *entity.EngScheduleDays
	dao.EngScheduleDays.Ctx(ctx).Where(dao.EngScheduleDays.Columns().LinkDate, today).Scan(&EngScheduleDays)
	if EngScheduleDays == nil {
		d.ASourceAndWords = ASourceAndWords
		d.AWordAndSentences = a_wordAndSentences
		d.WordsSql = distinctList
		d.Words = newWords
		dao.EngScheduleDays.Ctx(context.Background()).Insert(d)
	} else {
		if EngScheduleDays.Words != "" {
			EngScheduleDays.Words = EngScheduleDays.Words + newWords
		}
		if EngScheduleDays.WordsSql != "" {
			distinctList = distinctWordsSql(EngScheduleDays.WordsSql, distinctList) //旧与新融合
		}
		dao.EngScheduleDays.Ctx(ctx).Where(do.EngScheduleDays{LinkDate: today}).Update(do.EngScheduleDays{
			ASourceAndWords:   ASourceAndWords,
			AWordAndSentences: a_wordAndSentences,
			AWordDictation:    d.AWordDictation,
			Words:             EngScheduleDays.Words,
			WordsSql:          distinctList,
		})
	}
}

func Test_今日词汇分类处理(t *testing.T) {
	ctx := context.Background()
	today := strings.Split(gtime.Now().String(), " ")[0]
	// today = "2025-04-17"
	//s_wordsSql中没有s_association中有，则该联想词超出范围，不听写
	s_wordsSql := `tangible,attic,constellation,constellate,intricate,chord,theatrical,charcoal,respiratory,cavity,railing,maze,Scottish,cardiovascular,sociology,pharmacy,bakery,jealousy,haze,noticeable,zoom,gel,aerobic,excavation,factual,inscription,inscript,upheaval,fallout,avoidance,solemn,cranberry,autism,clumsy,terminology,rewarding,warden,microscopic,shadowy,stale,tempo,proactive,symmetry,intolerance,ascent,casserole,kayak,ardent,auditory,beige,,,,,,,,,,,,`
	// s_wordsSql, newWords, result, outRangeWords = filteWords(s_wordsSql, true)

	s_association := `

`
	s_sentence := `
unlike the railing the music chord and haze arent tangible
on the attic,you can use astronomical telescope to observe intricate constellation
your factual jealousy and autism is not so theatrical as you think
in the cavity.we use the charcoal to heat casserole
cranberry cant do plant respiration,but it still is aerobic
cardiovascular and vascular disease dont need any gel from pharmacy
with the tempo's zoom and ascent ,the auditory symmetry come out
inscription have the stale upheaval 
fallout4 is a solemn shadowy game,it make me be proactive to face survival
the ardent warden like rowing his kayak
this kind of terminology is clumsy
	`

	d := GetEngScheduleDays(today)
	// 更新联想
	s_association = strings.TrimPrefix(s_association, "\n")
	d.SAssociation = s_association
	EngStardict := entity.EngStardict{}
	for _, v := range strings.Split(s_association, "\n\n") {
		word := strings.Split(v, "\n")[0]
		if dao.EngStardict.Ctx(ctx).Where(dao.EngStardict.Columns().Word, word).Scan(&EngStardict); !strings.Contains(EngStardict.Association, v) {
			dao.EngStardict.Ctx(ctx).Where(dao.EngStardict.Columns().Word, word).Update(do.EngStardict{Association: (EngStardict.Association + "\n" + v)})
		}
	}

	SWordDictation, distinctList, newWords := OperateFilteredWords(ctx, s_wordsSql, today)
	var EngScheduleDays *entity.EngScheduleDays
	dao.EngScheduleDays.Ctx(ctx).Where(dao.EngScheduleDays.Columns().LinkDate, today).Scan(&EngScheduleDays)
	s_wordsSql = SetPreffex + s_wordsSql + SetSuffex
	if EngScheduleDays == nil {
		d.SWordsSql = s_wordsSql
		d.SAssociation = s_association
		d.SWordDictation = SWordDictation
		d.WordsSql = distinctList
		d.Words = newWords
		d.Sentences = s_sentence
		dao.EngScheduleDays.Ctx(context.Background()).Insert(d)
	} else {
		if EngScheduleDays.Words != "" {
			EngScheduleDays.Words = EngScheduleDays.Words + newWords
		}
		if EngScheduleDays.WordsSql != "" {
			distinctList = distinctWordsSql(EngScheduleDays.WordsSql, distinctList) //旧与新融合
		}
		dao.EngScheduleDays.Ctx(ctx).Where(do.EngScheduleDays{LinkDate: today}).Update(do.EngScheduleDays{
			SWordsSql:      s_wordsSql,
			SAssociation:   s_association,
			SWordDictation: SWordDictation,
			Words:          EngScheduleDays.Words,
			WordsSql:       distinctList,
		})
	}
}

// outwords, newWords, result, outRangeWords=范围内的词汇总，范围内的词汇去掉有firstMeetingDate或者mark的词后，需要建立PrimaryAssociation的词组，范围外的词汇
func filteWords(words string) (outwords, newWords, result, outRangeWords string) {
	ctx := context.Background()
	all := []entity.EngStardict{}

	wordsA := strings.Split(words, ",")
	result, outRangeWords, newWords = "", "", ""
	dao.EngStardict.Ctx(ctx).
		WhereIn(dao.EngStardict.Columns().Word, wordsA).
		Wheref(`((tag LIKE '%%%s%%' OR tag LIKE '%%%s%%' OR tag LIKE '%%%s%%' OR tag LIKE '%%%s%%' OR tag LIKE '%%%s%%') OR (frq>0 and frq <=4000))`, "雅思王陆听力语料库剑19", "真经", "807", "538", "词伙").
		Scan(&all)
	for _, v1 := range wordsA {
		if v1 == "" {
			continue
		}
		for i, v := range all {
			if v.Word == v1 {
				if v.PrimaryAssociation == "" {
					result += (v.Word + ",")
				}
				if v.FirstMeetingDate == "" {
					newWords += (v.Word + ",")
				}
				break
			}
			if i == len(all)-1 {
				words = strings.Replace(words, v1+",", "", 1)
				outRangeWords += (v1 + ",")
			}
		}
	}
	if len(all) == 0 {
		outRangeWords = words
		words = ""
	}
	outwords = words
	return
}

func Test_筛选出范围内词汇(t *testing.T) {
	words := `labyrinth,painkiller,Parkhurst,Pennington,perth,petition,physical education,pirate,pit,placement test,psycholinguistics,pushchair,quotation,Rhys,ribbon,roadworthy,ruddick,secondary school,shuttle bus,sick pay,rink,slaves,Spears,Spear,stereotype,tap water,tape measure,thore,traffic flow,trait,tranquiliser,urwin,vancouver,visual aids,Walkley,Walsham,watermill,Whitworth,wright,verbal,collaboration,syndrome,sibling,hormone,oak,genre,straw,spine,bizarre,medieval,kidney,affordable,notable,odor,bump,maple,gravel,methodology,impairment,amateur,nitrogen,toddler,correspondence,census,,,,,,,,,,,,,,,,,,,`
	outwords, newWords, result, outRangeWords := filteWords(words)
	println(fmt.Sprintf("范围内的词汇总 %s", SetPreffex+outwords+SetSuffex))
	println(fmt.Sprintf("去掉有firstMeetingDate或者mark的词后 %s", SetPreffex+newWords+SetSuffex))
	println(fmt.Sprintf("需要建立PrimaryAssociation的词组： '%s';", result))
	println("范围以外的词汇总" + outRangeWords)
}

func Test_筛选出欧陆意群的范围内词汇(t *testing.T) {
	ctx := context.Background()
	all := []entity.EngStardict{}
	words := `
infringe 违反，违背（法律、规则等）；侵犯，侵害（权益）；
invasion 侵略，入侵；涌入，大批进入；侵犯，干预；侵袭，扩散
	`
	wordsA := strings.Split(words, "\n")
	for i, v := range wordsA {
		arr := strings.Split(v, " ")
		wordsA[i] = arr[0]
	}
	result, filteredR, newW := "", "", ""
	dao.EngStardict.Ctx(ctx).
		WhereIn(dao.EngStardict.Columns().Word, wordsA).
		Wheref(`((tag LIKE '%%%s%%' OR tag LIKE '%%%s%%' OR tag LIKE '%%%s%%' OR tag LIKE '%%%s%%' OR tag LIKE '%%%s%%') OR (frq>0 and frq <=4000))`, "雅思王陆听力语料库剑19", "真经", "807", "538", "词伙").
		Scan(&all)
	for _, v1 := range wordsA {
		if v1 == "" {
			continue
		}
		for _, v := range all {
			if v.Word == v1 {
				if v.PrimaryAssociation == "" {
					filteredR += (v.Word + ",")
				}
				if v.FirstMeetingDate == "" {
					newW += (v.Word + ",")
				}
				result += (v.Word + ",")
				break
			}
		}
	}
	println(fmt.Sprintf("筛选出欧陆意群的范围内词汇 '%s';", result))
	println(fmt.Sprintf("生词'%s';", newW))
	println(fmt.Sprintf("需要建立PrimaryAssociation的词组： '%s';", filteredR))
}

func Test_词汇标记(t *testing.T) {
	ctx := context.Background()

	dao.EngStardict.Ctx(ctx).WhereNull(dao.EngStardict.Columns().RealFamiliarityRead).WhereGT(dao.EngStardict.Columns().Frq, 2631).WhereLT(dao.EngStardict.Columns().Frq, 2655).Update(do.EngStardict{RealFamiliarityRead: 1})

	read := ""
	for _, v := range strings.Split(read, ",") {
		_, err := dao.EngStardict.Ctx(ctx).Where(dao.EngStardict.Columns().Word, v).Update(do.EngStardict{RealFamiliarityRead: 1})
		if err != nil {
			fmt.Printf("err: %v\n", err)
		}
	}
	listen := ""
	for _, v := range strings.Split(listen, ",") {
		_, err := dao.EngStardict.Ctx(ctx).Where(dao.EngStardict.Columns().Word, v).Update(do.EngStardict{RealFamiliarityListen: 1})
		if err != nil {
			fmt.Printf("err: %v\n", err)
		}
	}
}

func Test_词汇听力标记(t *testing.T) {
	ctx := context.Background()
	all := []entity.EngStardict{}
	dao.EngStardict.Ctx(ctx).Where(dao.EngStardict.Columns().RealFamiliarityRead, 2).
		Order(dao.EngStardict.Columns().Frq).Order(dao.EngStardict.Columns().Word).Scan(&all)
	res := ""
	for _, v := range all {
		res += (v.Word + ",")
	}
	fmt.Printf("res: %v\n", res)
}
func Test_批量单词更新固定日期(t *testing.T) {
	// dateStr := "2025-04-24 09:05:06"
	// today := gtime.ParseTimeFromContent(dateStr, "Y-m-d H:i:s")
	ctx := context.Background()
	all := "categorize,diagonally,extra,furniture,hurl,fossil,accessory,superior,fully,hierarchical,persist,eliminate,wound,entrepreneur,etc,Etcetera,advertisement,resource,brief,chamber,adult,capacity,automobile,barrel,statistics,compromise,confront,extraordinary,sauce,Prosperity,enhance,religiousbelief,rare,prohibit,period,walk,work,tolerant,protein,powder,electronic,athletic,praise,appraise,bonus,dissert,classification,quote,asylum,comparison,vary,bomb,duration,construct,campaign,gasket,archive,commodity,generalisation,exhibition,dialogue,authority,competitor,humidity,career,chapter,climate,corpse,direction,director,faculty,garage,priority,prospectus,salad,edge,deposit,fever,cause,phenomenon,council,mortal,towel,tower,gear,woodland,parachute,restaurant,asylum,rubber,various,basin,jam,chandelier,absorb,desperate,were,broad,magnificent,prompt,sufficient,atmosphere,hospitality,inspiration,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,,," //
	arr := strings.Split(all, ",")
	dao.EngStardict.Ctx(ctx).WhereIn(dao.EngStardict.Columns().Word, arr).Update(do.EngStardict{FirstMeetingDate: "0000-00-00"})
}

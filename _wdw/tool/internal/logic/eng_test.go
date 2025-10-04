package logic

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"regexp"
	"sort"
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
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gtime"
	"golang.org/x/text/encoding/unicode"
	"golang.org/x/text/transform"

	unic "unicode"

	"github.com/hbollon/go-edlib"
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
				println(v.LinkDate + "的单词的组句\n" + v.Sentences)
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
	level, words := 4, `abortion, arrest,,,,,,,,`
	wordsA := strings.Split(words, ",")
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
	wordsA := strings.Split(words, ",")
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
	file, err := excelize.OpenFile(`D:\STUDY\英语\PTE\羊驼PTE\羊驼PTE资料圈-词汇\PTE易错难点单词 SST WFD.xlsx`)
	if err != nil {
		fmt.Printf("err: %v\n", err)
		return
	}
	DBNotExist := ""
	SheetMap := file.GetSheetMap()
	for i, v := range SheetMap {

		rows := file.GetRows(v)
		if i == 1 {
			v = "PTE易错词xlsxWFD"
		} else {
			continue
		}

		for _, v1 := range rows {
			word := v1[1]
			if word == "" {
				continue
			}
			var EngStardict *entity.EngStardict
			dao.EngStardict.Ctx(context.Background()).Where(dao.EngStardict.Columns().Word, word).Scan(&EngStardict)

			if EngStardict != nil && !strings.Contains(EngStardict.Tag, v) {
				EngStardict.Tag = strings.Replace(EngStardict.Tag, "PTE易错词xlsxSST", "PTE易错词xlsxWFD", 1)
				dao.EngStardict.Ctx(context.Background()).Where(dao.EngStardict.Columns().Id, EngStardict.Id).Update(do.EngStardict{Tag: EngStardict.Tag})
			} else if EngStardict == nil {
				DBNotExist += (word + ",")
			}
		}
	}

	println(DBNotExist)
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

func OperateAlldWords(ctx context.Context, sql, today string) (SWordDictation, wordList, newWords string) {
	SWordDictation, wordList = "", ""
	newWords = sql
	for _, v := range strings.Split(newWords, ",") {
		if v == "" {
			continue
		}
		EngStardict := entity.EngStardict{}
		dao.EngStardict.Ctx(ctx).Where(dao.EngStardict.Columns().Word, v).Scan(&EngStardict)
		if EngStardict.FirstMeetingDate == "" {
			dao.EngStardict.Ctx(ctx).Where(dao.EngStardict.Columns().Word, v).Update(do.EngStardict{FirstMeetingDate: today})
		} else if EngStardict.FirstMeetingDate != today && EngStardict.Mark == "" {
			dao.EngStardict.Ctx(ctx).Where(dao.EngStardict.Columns().Word, v).Update(do.EngStardict{Mark: today})
		}
	}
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
	// today = "2025-06-27"
	//s_wordsSql中没有s_association中有，则该联想词超出范围，不听写
	s_wordsSql := `beneficent,unthinking,unsight,oceanographer,landmass,smoothie,exoskeleton,composed,powerboat,measurably,underused,disabuse,magnanimity,banknote,dickens,weatherproof,backache,causally,shortsightedness,persuasiveness,outsource,upwelling,diffidence,artless,dyeing,sherd,aluminium,diagrammatic,fawn,armhole,demotic,pox,fanned,recomposition,,optimize,intercultural,disjoint,diffract,intertwine,platitude,supple,upwell,electrify,finest,billionaire,privatize`
	wordNeedSens := `oceanographer,upwell,magnanimity,disabuse,outsource,supple,optimize,intertwine,dickens,unthinking,fawn,platitude,,,,,,,,,,,,,,,,,,` //只抹除范围内单词的首次遇见日期因为之前可能背过这些范围外的单词，而只有范围内的单词是最近误操作的
	clear := false
	if clear {
		arr := strings.Split(s_wordsSql, ",")
		dao.EngStardict.Ctx(ctx).WhereIn(dao.EngStardict.Columns().Word, arr).
			Wheref(`((tag LIKE '%%%s%%' OR tag LIKE '%%%s%%' OR tag LIKE '%%%s%%' OR tag LIKE '%%%s%%' OR tag LIKE '%%%s%%' OR tag LIKE '%%%s%%') OR (frq>0 and frq <=8000))`, "雅思", "真经", "807", "538", "词伙", "PTE").
			Update(do.EngStardict{FirstMeetingDate: gdb.Raw("NULL")})
	}
	s_association := `

`
	s_sentence := `
The oceanographer studied the landmass near the powerboat.
The weatherproof jacket endured the upwell of unsight wind.
His magnanimity and persuasiveness won the debate.
beneficent woman disabused him of his artless and disjoint beliefs.
The banknote was composed of outsourced material.
The smoothie was supple and easy to drink.
optimize the way of diffracted light
Their fates intertwined in intercultural communication.
The pox from dickens caused panic.
The underused resources are unthinking to use 未充分利用的资源是不考虑使用的
the mini diffidence fawn comes out of the armhole
In demotic way but not platitude to tell
	`

	//排序按照先有句子在前
	head, tail := "", ""
	for _, v := range strings.Split(s_wordsSql, ",") {
		if s := search(v, s_sentence); s != "-1" {
			head += (v + ",")
		} else {
			tail += (v + ",")
		}
	}
	s_wordsSql = head + tail
	fmt.Printf("没有参与组句的单词: %v\n", tail)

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

	// SWordDictation, distinctList, newWords := OperateFilteredWords(ctx, s_wordsSql, today)
	SWordDictation, distinctList, newWords := OperateAlldWords(ctx, s_wordsSql, today)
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
			EngScheduleDays.Words = newWords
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

	//按照顺序给单词sentences字段赋值
	if wordNeedSens != "" && s_sentence != "" {
		for _, v := range strings.Split(wordNeedSens, ",") {
			if v != "" {
				for _, v1 := range strings.Split(s_sentence, "\n") {
					if len(v1) > 5 {
						if strings.Contains(v1, v) {
							EngStardict := entity.EngStardict{}
							dao.EngStardict.Ctx(ctx).Where(dao.EngStardict.Columns().Word, v).Scan(&EngStardict)
							if !strings.Contains(EngStardict.Sentences, v1) {
								if EngStardict.Sentences != "" {
									EngStardict.Sentences = EngStardict.Sentences + "\n" + v1 + "\n"
								} else {
									EngStardict.Sentences = v1 + "\n"
								}
								dao.EngStardict.Ctx(ctx).Where(dao.EngStardict.Columns().Word, v).Update(do.EngStardict{Sentences: EngStardict.Sentences})
							}
							wordNeedSens = strings.Replace(wordNeedSens, v, "", 1)
							break
						}
					}
				}
			}
		}
	}
	fmt.Printf("这些单词没找到句子wordNeedSens: %v\n", wordNeedSens)
}

// outwords, newWords, result, outRangeWords=范围内的词汇总，范围内的词汇去掉有firstMeetingDate或者mark的词后，需要建立PrimaryAssociation的词组，范围外的词汇
func filteWords(words string) (outwords, newWords, result, outRangeWords string) {
	ctx := context.Background()
	all := []entity.EngStardict{}

	wordsA := strings.Split(words, ",")
	result, outRangeWords, newWords = "", "", ""
	dao.EngStardict.Ctx(ctx).
		WhereIn(dao.EngStardict.Columns().Word, wordsA).
		Wheref(`((tag LIKE '%%%s%%' OR tag LIKE '%%%s%%' OR tag LIKE '%%%s%%' OR tag LIKE '%%%s%%' OR tag LIKE '%%%s%%' OR tag LIKE '%%%s%%') OR (frq>0 and frq <=8000))`, "雅思", "真经", "807", "538", "词伙", "PTE").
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
	words := `swell,decent,pearl,sauerkraut,stew,breach,sub,odd,fishy,hippie,pantry,`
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
		Wheref(`((tag LIKE '%%%s%%' OR tag LIKE '%%%s%%' OR tag LIKE '%%%s%%' OR tag LIKE '%%%s%%' OR tag LIKE '%%%s%%' OR tag LIKE '%%%s%%') OR (frq>0 and frq <=8000))`, "雅思", "真经", "807", "538", "词伙", "PTE").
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

func Test_批量单词更新固定日期(t *testing.T) {
	all := []entity.EngStardict{}
	ctx := context.Background()
	need := 38
	list := ""
	dao.EngStardict.Ctx(ctx).Wheref("frq>=4000 AND frq<8000 AND firstMeetingDate IS null ORDER BY frq LIMIT 100").Scan(&all)
	for i, v := range all {
		if i == need-1 {
			break
		}
		list += (v.Word + ",")
	}
	println(list)
}

func Test_矫正音标(t *testing.T) {

	ctx := context.Background()

	tbWords := []entity.EngTbWords{}
	dao.EngTbWords.Ctx(ctx).Scan(&tbWords)

	//直接增加发音字段
	for _, v := range tbWords {
		w := &entity.EngStardict{}
		dao.EngStardict.Ctx(ctx).Where(dao.EngStardict.Columns().Word, v.Word).Scan(&w)
		if w != nil {
			p := v.EnPronunciation
			p = strings.TrimPrefix(p, "[")
			p = strings.TrimSuffix(p, "]")
			if w.Phonetic != p {
				_, err := dao.EngStardict.Ctx(ctx).Where(dao.EngStardict.Columns().Id, w.Id).Update(do.EngStardict{PhoneticTBWord: p})
				if err != nil {
					fmt.Printf("err: %v\n", err)
				}
			}
		}
	}

	//对比最原始的音标进行操作
	// for _, v := range tbWords {
	// 	w := &entity.EngStardictPhonetic{}
	// 	dao.EngStardictPhonetic.Ctx(ctx).Where(dao.EngStardictPhonetic.Columns().Word, v.Word).Scan(&w)
	// 	if w != nil {
	// 		p := v.EnPronunciation
	// 		p = strings.TrimPrefix(p, "[")
	// 		p = strings.TrimSuffix(p, "]")
	// 		if p == "" && w.Phonetic != "" {
	// 			_, err := dao.EngStardict.Ctx(ctx).Where(dao.EngStardict.Columns().Word, w.Word).Update(do.EngStardict{Phonetic: w.Phonetic, PhoneticUpdated: 0})
	// 			if err != nil {
	// 				fmt.Printf("err: %v\n", err)
	// 			}
	// 		}
	// 	}
	// }
}

func Test_按照词频取一定数量的词汇列表(t *testing.T) {
	ctx := context.Background()
	all := []entity.EngStardict{}
	need, list := 50, ""
	dao.EngStardict.Ctx(ctx).Wheref(`firstMeetingDate is null and (tag LIKE '%%%s%%' OR tag LIKE '%%%s%%' OR tag LIKE '%%%s%%' OR tag LIKE '%%%s%%' OR tag LIKE '%%%s%%' OR tag LIKE '%%%s%%')`, "雅思", "真经", "807", "538", "词伙", "PTE").
		Order(dao.EngStardict.Columns().Frq).Order(dao.EngStardict.Columns().Word).Limit(100).
		// Offset(45).
		Scan(&all)
	for i, v := range all {
		if i == need-1 {
			break
		}
		list += (v.Word + ",")
	}
	println(list)
}

// 做到全词匹配实现记事本中的CTRL+F搜索功能，不区分大小写，考虑单词在开头结尾的情况
func query_regexp(str, s string) bool {
	// 构造正则表达式，使用 \b 表示单词边界，(?i) 表示不区分大小写
	pattern := fmt.Sprintf(`\b%s`, regexp.QuoteMeta(str))
	re := regexp.MustCompile(`(?i)` + pattern)
	matches := re.FindAllString(s, -1)
	have := len(matches) > 0
	return have
}

func search(str, s string) (res string) {
	// 构造正则表达式，使用 \b 表示单词边界，(?i) 表示不区分大小写 // 使用 \w* 来匹配子字符串前后的任意字母数字字符
	pattern := fmt.Sprintf(`%s\w*\b`, regexp.QuoteMeta(str))
	re := regexp.MustCompile(`(?i)` + pattern)
	matches := re.FindAllString(s, -1)
	if len(matches) == 0 {
		return "-1"
	}
	return matches[0]
}

type StartEndTime struct {
	StartTime int64
	Endime    int64
}
type Sentence struct {
	Word      string
	StartTime string //句子开始时间
	Sentence  string
}

func MillisecondToHMS(Millisecond int) (HMS string) {
	zeroTime := gtime.ParseTimeFromContent("00:00:00", "H:i:s")
	zeroTime = zeroTime.Add(time.Millisecond * time.Duration(Millisecond))
	HMS = zeroTime.Format("H:i:s")
	return
}
func SortAndTidySentence(arr []Sentence) (res string) {
	sort.SliceStable(arr, func(i int, j int) bool {
		return arr[i].StartTime < arr[j].StartTime
	})

	for _, v := range arr {
		res += (v.Word + "__" + v.StartTime + "__" + v.Sentence + "\n")
	}
	return
}

func Test_自动提取字幕标记过的单词句子(t *testing.T) {

	words := ""
	subtitle := `D:\迅雷下载\Jujutsu Kaisen\Season 01\Jujutsu Kaisen - S01E15 - Kyoto Sister School Exchange Event - Group Battle 1.srt`
	pbf := `D:\迅雷下载\Jujutsu Kaisen\Season 01\Jujutsu Kaisen - S01E15 - Kyoto Sister School Exchange Event - Group Battle 1.pbf`
	subtitleMAP := make(map[string]StartEndTime)
	subtitleMAPOrderKeys := []string{} //按照时间排序全文的句子
	pbfMap := make(map[int]string)
	sentenceMap := make(map[string]Sentence)
	wordsNotFindSens := make(map[string]string)                //句子里没找到标签记录的单词，出现在手记录标签时记录错了
	needTransSens, needSpeakSens := []Sentence{}, []Sentence{} //needTransSens由于自动生成的srt字幕句子节奏乱，得包含上一句和下一句才能有完整的上下文//只要是句子还得包含时间戳方便手动重新观看视频时直接跳跃
	skipBeforeDuration := 0                                    //跳过这个时间点之前的标签,毫秒数

	//todo 处理ass字幕文件？

	//srt整理为map[句子]时间段
	zeroTime := gtime.ParseTimeFromContent("00:00:00", "H:i:s")
	if file, err := os.OpenFile(subtitle, os.O_RDWR, 0666); err == nil {
		b, _ := io.ReadAll(file)
		linesStr := strings.Split(string(b), "\n")
		for i := 0; i < len(linesStr); i++ {
			line := linesStr[i]
			if strings.Contains(line, " --> ") {
				lineArr := strings.Split(line, " --> ")
				normalizedTimeStr := strings.Replace(lineArr[0], ",", ".", 1)
				gtimeC := gtime.ParseTimeFromContent(normalizedTimeStr, "H:i:s.u")
				Millisecond := gtimeC.Sub(zeroTime).Milliseconds()
				normalizedTimeStr1 := strings.Replace(lineArr[1], ",", ".", 1)
				normalizedTimeStr1 = strings.Replace(normalizedTimeStr1, "\r", "", 1)
				gtimeC1 := gtime.ParseTimeFromContent(normalizedTimeStr1, "H:i:s.u")
				Millisecond1 := gtimeC1.Sub(zeroTime).Milliseconds()
				//句子处理，有翻译的话结合翻译文本,有换行的话全部取消换行//有翻译时linesStr[i+1]是中文 linesStr[i+2]是英语
				finalSentence := ""
				for j := i + 1; j < len(linesStr)-1; j++ {
					linesStr[j] = strings.Replace(linesStr[j], "\r", "", 1)
					if linesStr[j] == "" {
						i = j + 1
						break
					}
					finalSentence += (linesStr[j] + " ")
				}
				subtitleMAP[finalSentence] = StartEndTime{StartTime: Millisecond, Endime: Millisecond1}
				subtitleMAPOrderKeys = append(subtitleMAPOrderKeys, finalSentence)
			}
		}
	}
	//pbf整理为map[duration]单词缩写
	if file, err := os.OpenFile(pbf, os.O_RDWR, 0666); err == nil {
		// 创建一个转换器直接将文件读为utf-8，假设文件是 UTF-16LE 编码
		reader := transform.NewReader(file, unicode.UTF16(unicode.LittleEndian, unicode.UseBOM).NewDecoder())
		b, _ := io.ReadAll(reader)
		linesStr := strings.Split(string(b), "\n")
		for i, line := range linesStr {
			if i > 0 && i < len(linesStr)-3 {
				lineArr := strings.Split(line, "*")
				dur := strings.Split(lineArr[0], "=")[1]
				pbfMap[gconv.Int(dur)] = lineArr[1]
			}
		}

	}
	//整理为map[句子]单词缩写，根据pbf记录的时间去找srt文件里的时间段
	for dur, word := range pbfMap {
		for sentence, times := range subtitleMAP {
			if times.StartTime <= int64(skipBeforeDuration) { //跳过这个时间点之前的标签,毫秒数
				continue
			}
			if dur >= int(times.StartTime) && dur <= int(times.Endime) {
				sentenceMap[sentence] = Sentence{StartTime: MillisecondToHMS(dur), Word: word, Sentence: sentence}
			}
		}
	}
	for sen, data := range sentenceMap {
		word := data.Word
		if word == " " { //处理需要翻译和单独理解的句子书签标记为" "
			//找全上下文,不行，太乱了句子太长
			// for i := 1; i < len(subtitleMAPOrderKeys)-2; i++ {
			// 	s0 := gconv.String(subtitleMAPOrderKeys[i-1])
			// 	s1 := gconv.String(subtitleMAPOrderKeys[i])
			// 	s2 := gconv.String(subtitleMAPOrderKeys[i+1])
			// 	if sen == s1 {
			// 		needTransSens += (s0 + s1 + s2 + "\n")
			// 	}
			// }
			needTransSens = append(needTransSens, data)
		} else if word == "@" {
			needSpeakSens = append(needSpeakSens, data)
		} else if word != "" {
			newWord := search(word, sen)
			if newWord != "-1" {
				data.Word = newWord
				sentenceMap[sen] = data
				words += (newWord + ",")
			} else {
				wordsNotFindSens[sen] = word
			}
		}
	}

	//找不到的单词可能是因为视频和字幕和你记录的书签时间点出现不一样，那就往上一句或者下一句寻找
	for sen, word := range wordsNotFindSens {
		for i := 1; i < len(subtitleMAPOrderKeys)-2; i++ {
			s0 := gconv.String(subtitleMAPOrderKeys[i-1])
			s1 := gconv.String(subtitleMAPOrderKeys[i])
			s2 := gconv.String(subtitleMAPOrderKeys[i+1])
			if sen == s1 {
				newWord := search(word, s0)
				if newWord != "-1" {
					data := sentenceMap[s0]
					data.Word = newWord
					sentenceMap[s0] = data
					delete(sentenceMap, sen)
					delete(wordsNotFindSens, sen)
					words += (newWord + ",")
					break
				}
				newWord = search(word, s2)
				if newWord != "-1" {
					data := sentenceMap[s0]
					data.Word = newWord
					sentenceMap[s2] = data
					delete(sentenceMap, sen)
					delete(wordsNotFindSens, sen)
					words += (newWord + ",")
					break
				}
				break
			} else if sen == s0 || sen == s2 { //极端情况边界处理，第一句则找后一句，最后一句则找前一句，刚好都是s1
				newWord := search(word, s1)
				if newWord != "-1" {
					data := sentenceMap[s0]
					data.Word = newWord
					sentenceMap[s1] = data
					delete(sentenceMap, sen)
					delete(wordsNotFindSens, sen)
					words += (newWord + ",")
					break
				}
			}
		}
		if word, ok := wordsNotFindSens[sen]; ok {
			println("还是没找到" + word)
		}
	}

	// words := "literal,ion,hang,census,coordinate,armor,mule,morale,territory,surge,cosmic,proportion,,owe,temptation,crap,mild,,territory,microscopic,lettuce,mess,tangible,collective,dice,particle,tricky,resentment,pal,shove,butt,wallow,wrinkle,ale,chick,crumb,hitch,prize,folk,jurisdiction,counsel,spike,traitor,vaguely,gill,,,,,"
	// subtitle := `D:\迅雷下载\电影\复仇者联盟4\Avengers.Endgame.2019.1080p.WEB-DL.DD5.1.H264-FGT.繁体&英文.srt`
	outwords, newWords, result, outRangeWords := filteWords(words)
	outwordsArr := strings.Split(outwords, ",")
	recordedSentences, recordedSentencesNewWords := []Sentence{}, []Sentence{}

	for _, was := range sentenceMap {
		for _, word := range outwordsArr {
			if word == was.Word {
				if strings.Contains(newWords, was.Word) {
					recordedSentencesNewWords = append(recordedSentencesNewWords, was)
				} else {
					recordedSentences = append(recordedSentences, was)
				}
				break
			}
		}
	}

	fmt.Printf("words: %v\n", words)
	println(fmt.Sprintf("范围内的词汇总 %s", SetPreffex+outwords+SetSuffex))
	println(fmt.Sprintf("去掉有firstMeetingDate或者mark的词后 %s", SetPreffex+newWords+SetSuffex))
	println(fmt.Sprintf("需要建立PrimaryAssociation的词组： '%s';", result))
	println("范围以外的词汇总" + outRangeWords)

	fmt.Printf("wordsNotFindSens: %v\n", wordsNotFindSens)
	fmt.Printf("needSpeakSens:\n %v", SortAndTidySentence(needSpeakSens))
	println("旧单词以及句子汇总:\n" + SortAndTidySentence(recordedSentences))
	println("新单词以及句子汇总:\n" + SortAndTidySentence(recordedSentencesNewWords))
	fmt.Printf("needTransSens:\n %v", SortAndTidySentence(needTransSens))
}

// 光有单词也不行，得有单词所在句子的时间戳，不然容易出现forge的单词找到forget的句子
func Test_录入词汇的句子(t *testing.T) {
	ctx := context.Background()
	input := `
forge__00:01:23__it's not easy to forge packs with others
retrieve__00:02:32__to go retrieve the six fingers from jujutsu tech
stale__00:05:08__yeah we'll record us playing catch with a stale rice ball while discussing it
clan__00:09:23__ he's talented more so even than the head of the clan 
slack__00:13:22__now now you heard his explanation we should cut him some slack
lousy__00:16:56__you're lousy tasting women for long enough你对女人的品味很差，我忍的够久了
faction__00:19:17__lately they understand human speech and they formed a faction
sabotage__00:12:39__absolutely no other rules of course you're welcome to sabotage the others 
	`
	separator := "__"
	notFindInDb := ""
	recordWords := ""
	for _, v := range strings.Split(input, "\n") {
		arr := strings.Split(v, separator)
		if len(arr) == 3 {
			var w *entity.EngStardict
			dao.EngStardict.Ctx(ctx).Where(do.EngStardict{Word: arr[0]}).Scan(&w)
			finalSentence := arr[1] + separator + arr[2] + "\n"
			if w != nil && w.Word != "" && !strings.Contains(w.Sentences, arr[2]) {
				if w.Sentences != "" {
					w.Sentences = w.Sentences + "\n" + finalSentence
				}
				dao.EngStardict.Ctx(ctx).Where(do.EngStardict{Word: arr[0]}).Update(do.EngStardict{Sentences: w.Sentences})
				recordWords += (w.Word + ",")
			}
			if w == nil {
				notFindInDb += (arr[0] + ",")
			}
		}
	}

	fmt.Printf("notFindInDb: %v\n", notFindInDb)
	fmt.Printf("记录了句子的单词列表recordWords: %v\n", recordWords)
}

func Test_生成听力资源(t *testing.T) {
	ctx := context.Background()
	all := []entity.EngStardict{}
	dao.EngStardict.Ctx(ctx).Wheref(`audio is null and frq>2500 and frq<=8000`).
		Order("frq").Order("word").Batch(100).Scan(&all)
	rate, route, PrimaryAssociation := "", "../../audio/words/", ""
	fullPath := `D:/VSCODE/MyDataBase/_wdw/tool/audio/words/`
	for _, v := range all {

		// rate = "--rate=+30%" //1.3倍速
		//文件名处理
		fileWord := fmt.Sprintf("%s-%s.mp3", v.Word, "1")
		speaking := v.Word
		if PrimaryAssociation == "" && !FindPrimaryAssociationAudio(route, fileWord) {
			cmd := exec.Command("edge-tts-go", "--voice", "en-GB-LibbyNeural", rate, "--text", speaking, "--write-media", route+fileWord)
			// fmt.Printf("cmd.String(): %v\n", cmd.String())
			err := cmd.Run()
			if err != nil {
				var stderr bytes.Buffer
				cmd.Stderr = &stderr //看到更具体的错误
				fmt.Printf("@speaking:%s @err: %v @stderr: %v", speaking, err, stderr.String())
			} else {
				dao.EngStardict.Ctx(ctx).Where(do.EngStardict{Id: v.Id}).Update(do.EngStardict{Audio: fullPath + fileWord})
			}
		}

	}
}

func Test_导出schedule句子区分到obsidian(t *testing.T) {
	ctx := context.Background()
	var results []*entity.EngScheduleDays
	dao.EngScheduleDays.Ctx(ctx).Scan(&results)
	s_w := make(map[string]map[string][]string)
	days := []string{}
	for _, v := range results {
		if v.Words != "" && v.Sentences != "" {
			days = append(days, v.LinkDate)
			ss := strings.Split(v.Sentences, "\n")
			ww := strings.Split(v.Words, ",")
			s_w[v.LinkDate] = make(map[string][]string)
			for _, sen := range ss {
				if sen == "" {
					continue
				}
				sw := strings.Split(sen, " ")
				s_w[v.LinkDate][sen] = []string{}
				for _, sw1 := range sw {
					for i := len(ww) - 1; i >= 0; i-- {
						w := ww[i]
						similarity := edlib.JaroWinklerSimilarity(w, sw1)
						if similarity >= 0.9 {
							ww = append(ww[:i], ww[i+1:]...)
							arr := s_w[v.LinkDate][sen]
							arr = append(arr, "#"+w)
							s_w[v.LinkDate][sen] = arr
						}
					}
				}
			}
		}
	}

	sort.SliceStable(days, func(i, j int) bool {
		t1 := gtime.ParseTimeFromContent(days[i], "2006-01-02")
		t2 := gtime.ParseTimeFromContent(days[j], "2006-01-02")
		return t1.Before(t2)
	})

	resultStr := ""
	for _, day := range days {
		v := s_w[day]
		resultStr += ("\n" + "# " + day + "\n")
		for sen, words := range v {
			wordstr := strings.Join(words, " ")
			arr := []byte(sen)
			if arr[len(arr)-1] == '\n' {
				resultStr += (wordstr + "\n" + sen + "\n")
			} else {
				resultStr += (wordstr + "\n" + sen + "\n\n")
			}
		}
	}

	file, err := os.Create("db-sentences-remix-code.md")
	defer file.Close()
	if err == nil {
		_, err1 := file.Write([]byte(resultStr))
		if err1 != nil {
			fmt.Printf("err1: %v\n", err1)
		}
	}

}

type EngStardictForHumanQuery struct {
	Word            string `json:"word"                    orm:"word"                  ` //
	Phonetic        string `json:"phonetic"                orm:"phonetic"              ` //
	PhoneticTBWord  string `json:"phonetic_tb_word"        orm:"phoneticTBWord"        ` // 新音标
	PhoneticSimilar string `json:"phonetic_similar"        orm:"phoneticSimilar"       ` // 发音一样或者很接近的词
	SpellSimilar    string `json:"spell_similar"           orm:"spellSimilar"          ` // 形近区分
	Definition      string `json:"definition"              orm:"definition"            ` //
	Translation     string `json:"translation"             orm:"translation"           ` //
	OtherTrans      string `json:"other_trans"             orm:"otherTrans"            ` //
	// Tag                string `json:"tag"                     orm:"tag"                   ` //
	Frq                int    `json:"frq"                     orm:"frq"                   ` //
	PrimaryAssociation string `json:"primary_association"     orm:"primary_association"   ` // 首要联想,也是用来听写的primary association中英文混杂
	CommonCollection   string `json:"common_collection"       orm:"common_collection"     ` //
	Sentences          string `json:"sentences"               orm:"sentences"             ` // 组句
	Root               string `json:"root"                    orm:"root"                  ` // 含义或者已经不是单词型的词根
	RootExchange       string `json:"root_exchange"           orm:"root_exchange"         ` // 单词词性变化后的变形所属于的词根分组
	// Affix                string      `json:"affix"                   orm:"affix"                 ` // 词缀及解释
	// Suffix               string      `json:"suffix"                  orm:"suffix"                ` //
	Association string `json:"association"             orm:"association"           ` // 联想，连接旧知识点
	Audio       string `json:"audio"                   orm:"audio"                 ` // 音频位置
	// SenseGroupEudic      string      `json:"sense_group_eudic"       orm:"senseGroupEudic"       ` //
	// SenseGroupDescEudic  string      `json:"sense_group_desc_eudic"  orm:"senseGroupDescEudic"   ` //
	// SenseGroup           string      `json:"sense_group"             orm:"senseGroup"            ` //
	// SenseGroup1          string      `json:"sense_group_1"           orm:"senseGroup1"           ` //
	// SenseGroup2          string      `json:"sense_group_2"           orm:"senseGroup2"           ` //
	// SenseGroup2Desc      string      `json:"sense_group_2_desc"      orm:"senseGroup2Desc"       ` //
	Antonym          string `json:"antonym"                 orm:"antonym"               ` //
	FirstMeetingDate string `json:"first_meeting_date"      orm:"firstMeetingDate"      ` //
	// NeedntDictation      int         `json:"neednt_dictation"        orm:"needntDictation"       ` // 1=不用再听写 2=高频词单独挑选出来需要听写的
	// ErrRecordDictation   string      `json:"err_record_dictation"    orm:"errRecordDictation"    ` // 经常写错的记录
	// AllDictation         int         `json:"all_dictation"           orm:"allDictation"          ` // 听写次数
	// ErrDictation         int         `json:"err_dictation"           orm:"errDictation"          ` // 错误次数
	// Idiom                string      `json:"idiom"                   orm:"idiom"                 ` // 习语的句子或短语
	// CorrectPronunciation *gtime.Time `json:"correct_pronunciation"   orm:"correctPronunciation"  ` // 需要纠正发音，记录产生这个想法的时间
	// CNtoEN               *gtime.Time `json:"c_nto_en"                orm:"CNtoEN"                ` // 想用英语表达思考时想不起来单词
	// CNtoENTips           string      `json:"c_nto_en_tips"           orm:"CNtoENTips"            ` // 想不起来的关键概念

}

func Test_开启浏览器本地监听(t *testing.T) {
	ctx := context.Background()

	fileContent := ""
	subtitle := `C:\Users\aikxi\OneDrive\应用\remotely-save\english\字幕\Jujutsu Kaisen - S01E23 - The Origin of Blind Obedience - 2.md`
	file, err := os.OpenFile(subtitle, os.O_RDWR, 0666)
	if err == nil {
		defer file.Close()
		b, _ := io.ReadAll(file)
		fileContent = string(b)
	}

	html := `
	  <html>
	  <head><meta charset="utf-8"></head>
	  <body>
		<h3>html显示单词</h3>
		<pre>` + `%s` + `</pre>
		<p><a href="` + `%s` + `" target="_blank">打开音频</a></p>
	  </body>
	  </html>`
	// 创建一个默认的服务器对象
	s := g.Server()
	s.SetServerRoot("D:/VSCODE/MyDataBase/_wdw/tool/audio/words")
	// 绑定一个路由和处理函数
	s.BindHandler("GET:/query/*any", func(r *ghttp.Request) {
		m := r.GetRouterMap()
		word := m["any"]
		w := EngStardictForHumanQuery{}
		dao.EngStardict.Ctx(ctx).Where(do.EngStardict{Word: word}).
			Wheref(`(tag LIKE '%%%s%%' OR tag LIKE '%%%s%%' OR tag LIKE '%%%s%%' OR tag LIKE '%%%s%%' OR tag LIKE '%%%s%%' OR tag LIKE '%%%s%%') OR (frq>0 and frq <=8000) OR mark IS NOT null`, "雅思", "真经", "807", "538", "词伙", "PTE").
			Scan(&w)
		audioFileArr := strings.Split(w.Audio, "/")
		audioFile := audioFileArr[len(audioFileArr)-1]
		HttpFileSuperLink := "http://localhost:8080/" + audioFile //本地文件超链接，浏览器能直接打开的
		pretty, _ := json.MarshalIndent(w, "", "  ")              //格式化为人类看的json

		if w.Word != "" && !strings.Contains(fileContent, " #"+w.Word+" ") {
			if strings.Contains(fileContent, " "+w.Word+" ") {
				fileContent = strings.Replace(fileContent, " "+w.Word+" ", " #"+w.Word+" ", -1)
			} else if strings.Contains(fileContent, " "+w.Word) {
				fileContent = strings.Replace(fileContent, " "+w.Word, " #"+w.Word+" ", -1)
			}

			_, err = file.Seek(0, 0)
			file.Write([]byte(fileContent))
			file.Sync()
		}

		// 设置响应头，指定返回内容为 JSON 格式:cite[7]
		// r.Response.Header().Set("Content-Type", "application/json")
		// r.Response.Write(pretty)

		html := fmt.Sprintf(html, string(pretty), HttpFileSuperLink)
		// r.Response.Header().Set("Content-Type", "text/html; charset=utf-8") //可不写
		r.Response.Write(html)
	})
	s.SetPort(8080)
	s.Run()
}

func removePunctuationStrings(text string) string {
	// 预分配足够容量，减少扩容
	result := strings.Builder{}
	result.Grow(len(text)) // 预分配空间
	for _, r := range text {
		// 保留字母、数字、空格

		if unic.IsLetter(r) || unic.IsNumber(r) || unic.IsSpace(r) || r == '#' {
			result.WriteRune(r)
		} else {
			// 将标点符号替换为空格（可选）
			// result.WriteRune(' ')
		}
	}
	return result.String()
}
func Test_自动检测并替换obsidian文件标签(t *testing.T) {
	ctx := context.Background()
	prettyRes, sqlRes := "", ""
	//resultFile := `C:\Users\aikxi\OneDrive\应用\remotely-save\english\自动检测并替换obsidian文件标签_结果`
	subtitle := `C:\Users\aikxi\OneDrive\应用\remotely-save\english\六级\2022.06六级第1套.md`
	// subtitle = `C:\Users\aikxi\OneDrive\应用\remotely-save\english\字幕\Jujutsu Kaisen - S01E22 - The Origin of Blind Obedience.md`
	if file, err := os.OpenFile(subtitle, os.O_RDWR, 0666); err == nil {
		b, _ := io.ReadAll(file)
		linesStr := strings.Split(string(b), "\n")
		for i, v := range linesStr {
			if strings.Contains(v, "and appreciate far mor") {
				fmt.Printf("v: %v\n", v)
			}
			if strings.Contains(v, "#") && !strings.Contains(v, "##") {
				v1 := removePunctuationStrings(v)
				ss := strings.Split(v1, "#")
				for j := 1; j < len(ss); j++ {
					ww := strings.Split(ss[j], " ")
					word := ww[0]
					if word == "prevalence" {
						fmt.Printf("word: %v\n", word)
					}
					w := EngStardictForHumanQuery{}
					dao.EngStardict.Ctx(ctx).Where(do.EngStardict{Word: word}).
						Wheref(`(tag LIKE '%%%s%%' OR tag LIKE '%%%s%%' OR tag LIKE '%%%s%%' OR tag LIKE '%%%s%%' OR tag LIKE '%%%s%%' OR tag LIKE '%%%s%%') OR (frq>0 and frq <=8000) OR mark IS NOT null`, "雅思", "真经", "807", "538", "词伙", "PTE").
						Scan(&w)
					if w.Word == "" {
						v = strings.Replace(v, word, "#"+word, 1)
						linesStr[i] = v
					} else {
						pretty, _ := json.MarshalIndent(w, "", "  ")
						prettyRes += string(pretty)
						sqlRes += (w.Word + ",")
					}
				}

			}
		}

		resultStr := strings.Join(linesStr, "\n")
		file.Seek(0, 0)
		_, err1 := file.Write([]byte(resultStr))
		if err1 != nil {
			fmt.Printf("err1: %v\n", err1)
		}

		fmt.Printf("prettyRes: %v\n", prettyRes)
		fmt.Printf("sqlRes: %v\n", sqlRes)
	}

}

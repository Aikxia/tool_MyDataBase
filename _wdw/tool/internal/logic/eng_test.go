package logic

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"
	"tool/internal/dao"
	"tool/internal/model/do"
	"tool/internal/model/entity"

	"github.com/gogf/gf/container/gset"
	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	"github.com/gogf/gf/os/gtime"
	"github.com/gogf/gf/util/gconv"
	"github.com/gogf/gf/v2/frame/g"
)

var (
	days_to_add []int  = []int{1, 2, 3, 5, 8, 13, 21}
	PIECE       string = "PIECE"
)

func Test_将欧路词典意群存入数据库(t *testing.T) {
	str := `
inform 普通用词，指传达事实或信息，或指经过研究或调查而获得的事实或信息。
acquaint 指提供有关信息或情况使某人熟悉某些过程或复杂的情况。
notify 指正式通知需要注意的事情。
advise 指正式通知某件重要事，所通知的事情与被通知的人有关。
`
	isCheckFreq := false

	arr := strings.Split(str, "\n")
	for i := 0; i < len(arr); i++ {
		if arr[i] == "" {
			arr = append(arr[:i], arr[i+1:]...)
			i--
		}
	}

	groups := `工作,,通知`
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

func Test_插入从今天起的记忆曲线日历(t *testing.T) {
	dateStr := ""
	today := time.Time{}
	if false {
		dateStr = "2024-11-25"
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
			Words:    `repave,high-schoolers,cost-effective,Directorship,skyrocket,insult,terrific,start-off,managerial,electronics,bacon,loneliness,habitual,socializing,irrationally,strip,kindergarten,near-sighted,up-to-date,Porter,corp,Corps`,
		})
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
		if v.Day1 == date_str || v.Day2 == date_str || v.Day3 == date_str || v.Day5 == date_str || v.Day8 == date_str {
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
	println(fmt.Sprintf("SET @my_list = '%s';", wordsStr))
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
	// println(fmt.Sprintf("SET @my_list = '%s';", strings.Join(words, ",")))
	s, words = []entity.EngStardict{}, []string{}
	dao.EngStardict.Ctx(context.Background()).WhereIn(dao.EngStardict.Columns().SenseGroup2, group2.Slice()).Scan(&s)
	for _, v := range s {
		words = append(words, v.Sw)
	}
	//SenseGroup2
	println(fmt.Sprintf("SET @my_list = '%s';", strings.Join(words, ",")))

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
	println(fmt.Sprintf("SET @my_list = '%s';", strings.Join(markedkDaysWords, ",")))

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

func Test_根据标记生词顺序单词数据(t *testing.T) {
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
	println(fmt.Sprintf("SET @my_list = '%s';", strings.Join(words, ",")))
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

func Test_批量更新首次遇见时间(t *testing.T) {

	res, _ := g.DB("eng").Query(context.Background(), `	SELECT  
		   ROW_NUMBER() OVER (ORDER BY frq) AS row_num,
		id,
		word, 
		phonetic,
		checkEveryday,
		phoneticSimilar,
		exchange,
		primary_association,
		translation,  
		otherTrans, 
		frq,
		senseGroup,  
		senseGroup1,  
		senseGroup2, 
		senseGroup2Desc, 
		phoneticSimilar, 
		spellSimilar, 
		antonym, 
		common_collection, 
		sentences,  
		root, 
		root_exchange,
		association,
		output,
		compressAndTeach,
		custom,
		firstMeetingDate,
	   checkEveryday
		FROM sqlite3.stardict 
		
WHERE frq!=0 AND frq<=4000 AND firstMeetingDate!='0000-00-00' AND length(word)<=6;`)

	arr := `church,victim,stock,reveal`
	all := []int{}
	for i, v := range res {
		s := entity.EngStardict{}
		gconv.Struct(v, &s)
		if i <= 150 && !strings.Contains(arr, s.Word) {
			all = append(all, s.Id)
		}
	}
	dao.EngStardict.Ctx(context.Background()).WhereIn(dao.EngStardict.Columns().Id, all).Update(do.EngStardict{FirstMeetingDate: "0000-00-00"})

}

func Test_更新所有双逗号后面的熟悉词汇的首次遇见时间(t *testing.T) {

	res, _ := dao.EngScheduleDays.Ctx(context.Background()).All()

	all := []string{}
	for _, v := range res {
		s := entity.EngScheduleDays{}
		gconv.Struct(v, &s)
		// if strings.Contains(s.Words, "motion") {
		// 	break
		// }
		s.Words = strings.Replace(s.Words, "\n", "", -1)
		s.Words = strings.Replace(s.Words, "\r", "", -1)
		arr := strings.Split(s.Words, ",,")
		if len(arr) >= 2 {
			arr1 := strings.Split(arr[1], ",")
			all = append(all, arr1...)
			if len(arr) > 2 {
				fmt.Printf("s.LinkDate: %v\n", s.LinkDate)
			}
		}
	}
	dao.EngStardict.Ctx(context.Background()).WhereIn(dao.EngStardict.Columns().Word, all).Update(do.EngStardict{FirstMeetingDate: "0000-00-00"})

}

func Test_批量更新首次遇见时间1(t *testing.T) {

	data := []entity.EngStardict{}
	dao.EngStardict.Ctx(context.Background()).WhereNotNull(dao.EngStardict.Columns().PrimaryAssociation).WhereNot(dao.EngStardict.Columns().PrimaryAssociation, "").Scan(&data)

	for _, v := range data {
		if v.CommonCollection == "" {
			dao.EngStardict.Ctx(context.Background()).Where(dao.EngStardict.Columns().Id, v.Id).Update(do.EngStardict{CommonCollection: v.PrimaryAssociation})

		}
	}

}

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
	"github.com/gogf/gf/os/gtime"
	"github.com/gogf/gf/util/gconv"
)

var (
	days_to_add []int  = []int{1, 2, 3, 5, 8, 13, 21}
	PIECE       string = "PIECE"
)

func Test_将欧路词典意群存入数据库(t *testing.T) {
	str := `
excess 指超过了限度、标准或界线。
surplus 通常指数量或量的过剩。
`
	isCheckFreq := false

	arr := strings.Split(str, "\n")
	for i := 0; i < len(arr); i++ {
		if arr[i] == "" {
			arr = append(arr[:i], arr[i+1:]...)
			i--
		}
	}

	groups := `描述形容,,过多无节制`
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
	d.Words = `uphold,contempt,consolidate,consolidation,plumbing,coincide`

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

func Test_文章单词分类以及打标签(t *testing.T) {
	//若4k频率以上又想记录，则单独处理
	ctx := context.Background()
	all := []entity.EngStardict{}
	words := `frown,subdivision,grand,dozen,half-dozen,appliance,panel,excess,utility,grid,metering,kilowatt,prohibitive,meter,low-power`
	wordsA := strings.Split(words, ", ")
	results := ""
	for i := 0; i < len(wordsA); i++ {
		w := wordsA[i]
		if strings.Contains(w, ",") {
			wordsA[i] = ""
			wordsA1 := strings.Split(w, ",")
			wordsA = append(wordsA, wordsA1...)
		}
	}
	dao.EngStardict.Ctx(ctx).
		WhereIn(dao.EngStardict.Columns().Word, wordsA).
		Wheref(`((tag LIKE '%%%s%%' OR tag LIKE '%%%s%%' OR tag LIKE '%%%s%%' OR tag LIKE '%%%s%%' OR tag LIKE '%%%s%%') OR (frq>0 and frq <=4000))`, "雅思王陆听力语料库剑19", "真经", "807", "538", "词伙").
		Scan(&all)
	for _, v1 := range wordsA {
		for _, v := range all {
			if v.Word == v1 {
				results += (v.Word + ",")
				break
			}
		}
	}
	println(fmt.Sprintf("SET @my_list = '%s';", results))
}

// 新词都用fst，旧词都用mark标记起始日期，一开始用mark是因为fst可以标记0000-00-00所以不能合并这两个字段,mark还有我已经认真分类过的含义
func OperateWordsFromSql(ctx context.Context, sql, today string, newWords *string) (SWordDictation, wordList string) {
	org := strings.Split(sql, "\n")
	res := *newWords
	allEngStardict := []entity.EngStardict{}
	for _, v := range org {
		if strings.Contains(v, "SET @my_list") {
			s := strings.TrimLeft(v, "SET @my_list = '")
			s = strings.TrimRight(s, "';")
			SWordDictation = s
			for _, v := range strings.Split(s, ",") {
				EngStardict := entity.EngStardict{}
				dao.EngStardict.Ctx(ctx).Where(dao.EngStardict.Columns().Word, v).Scan(&EngStardict)
				allEngStardict = append(allEngStardict, EngStardict)
				if EngStardict.FirstMeetingDate == "" {
					dao.EngStardict.Ctx(ctx).Where(dao.EngStardict.Columns().Word, v).Update(do.EngStardict{FirstMeetingDate: today})
					res += (v + ",")
				} else if EngStardict.FirstMeetingDate != today && EngStardict.Mark == "" {
					dao.EngStardict.Ctx(ctx).Where(dao.EngStardict.Columns().Word, v).Update(do.EngStardict{Mark: today})
				}
			}
		}
	}
	newWords = &res

	//音频生成
	// return
	genAudio(allEngStardict)

	//分组处理，不同组通过",,"分隔
	SWordDictation = strings.Replace(SWordDictation, ",,", "\n", -1)
	wordList = strings.Replace(SWordDictation, "\n", ",", -1)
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
	today = "2025-01-02"
	d := GetEngScheduleDays(today)
	//文章内的词一定都是范围内的词，或者你认可的词
	ASourceAndWords := `
D:\STUDY\英语\四六级\英语四级历年真题及答案解析（1989-2023年）\英语四级历年真题答案\2013年6月CET4\2013年6月第一套\2013年6月四级考试真题与精析(第1套) - 副本.doc
SET @my_list = 'frown,grand,dozen,appliance,panel,utility,grid,meter,excess';
	`
	a_wordAndSentences := `
frown
The Gatais used to frown when they received power bills that routinely topped $200
dozen
one of a half-dozen resident area
appliance
mostly by using low-power appliances and solar panels
excess
the excess flows into the utility’s power grid. The residents are billed by “net metering”
grid
they pay for the amount of power they tap off the grid, less the kilowatts they feed into it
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
		file = fmt.Sprintf("%s-%s-%s.mp3", Word, "1", sntc)
		if !FindPrimaryAssociationAudio(route, file) {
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
	newWords := ""
	_, distinctList := OperateWordsFromSql(ctx, ASourceAndWords, today, &newWords)
	d.AWordDictation = strings.TrimRight(d.AWordDictation, ",")
	var EngScheduleDays *entity.EngScheduleDays
	dao.EngScheduleDays.Ctx(ctx).Where(dao.EngScheduleDays.Columns().LinkDate, today).Scan(&EngScheduleDays)
	if EngScheduleDays == nil {
		d.ASourceAndWords = ASourceAndWords
		d.AWordAndSentences = a_wordAndSentences
		d.WordsSql = distinctList
		dao.EngScheduleDays.Ctx(context.Background()).Insert(d)
	} else {
		if EngScheduleDays.Words != "" {
			newWords = EngScheduleDays.Words + newWords
		}
		if EngScheduleDays.WordsSql != "" {
			distinctList = distinctWordsSql(EngScheduleDays.WordsSql, distinctList) //旧与新融合
		}
		dao.EngScheduleDays.Ctx(ctx).Where(do.EngScheduleDays{LinkDate: today}).Update(do.EngScheduleDays{
			ASourceAndWords:   ASourceAndWords,
			AWordAndSentences: a_wordAndSentences,
			AWordDictation:    d.AWordDictation,
			Words:             newWords,
			WordsSql:          distinctList,
		})
	}
}

func Test_今日词汇分类处理(t *testing.T) {
	ctx := context.Background()
	today := strings.Split(gtime.Now().String(), " ")[0]
	today = "2025-01-01"
	//s_wordsSql中没有s_association中有，则该联想词超出范围，不听写
	s_wordsSql := `
SET @my_list = 'pace,stride,,composition,essay,thesis,dissertation,,stake,pole,,minor,negligible,,draft,outline,diagram,plot,sketch,blueprint,,yell,roar,,spin,rotate,,crop,harvest,yield,,fence,enclose,barrier,,resort,deck,Jew,volume,cable,peak,hip,wipe,cap,arise,wage,snap,gear';
`
	s_association := `
essay
composition 多指学校里老师给学生的作文练习。
article 多指在报刊、杂志上发表的非文艺性的文章，包括新闻报导、学术论文等。
essay 指任何一种非小说性的，篇幅不长、结构简练的文章，如论说文、报道、评论、讽刺性杂文等。
    essay test n. 申论方式测验
paper 正式用词，多指在学术刊物上发表或在学术会议上宣读的专题论文，也指高等学校的学期论文，或学校里的作文练习。
prose 专指散文。
thesis 既可指毕业论文、学位论文，又可指一般的为阐述学术观点而写的论文。
    graduation thesis 毕业论文；毕业设计
    thesis defense 论文答辩
theme 一般指大学或高中生作为作业所写的篇幅有限、较完整论述某个观点的文章。也可指作品或谈话的主要论题。
dissertation 书面语用词，指独立研究后所写的较为详细的专题文章；也可指学位论文。
    academic dissertation 学位论文；学术论文

yell
cry 一般指因恐惧、痛苦、惊奇等而喊叫。
shout 指有意识地高声喊叫，常用于提出警告、发命令或唤起注意等。
exclaim 多指因高兴、愤怒、痛苦、惊讶等突发感情而高声喊叫。
roar 指发出大而深沉的声音、吼叫或咆哮。
    roar and growl
scream 指因恐具、快乐或痛苦而发出的尖叫声。
shriek 指因惊恐、痛苦等或其它感情而发出比scream更为尖锐、刺耳的叫声。
yell 多指求援、鼓励时的呼叫。也可指因外界因素刺激而发出尖厉声音。
    yell for help
    yell to encourage
call 指大声说话或喊叫，以引起某人的注意。

draft
draft 用作动词时指按准确比例设计或打样；作名词时专指精确的草图或草案。
    first draft 初稿
    draft beer 生啤酒
    on draft (啤酒)散装的，可从容器中随时直接汲出的;(啤酒)散装的，可从容器中随时直接汲出的;
    bank draft [经]银行汇票，银行票据
    draft plan 草图，草案
outline 主要给出事物要点或轮廓，强调简化了的整体。
    in outline ◎画…的草图(或轮廓);◎概括地，扼要地;
    general outline 大纲，概要
    outline view n. 大纲视图
    outline map 略图
diagram 侧重指用图形、图表等来说明。
    block diagram 框图；方块图
    flow diagram 流程图；作业图
plot 可与draft和diagram换用，但侧重于表示具体的点、面、部分或目标，从而使相互关系以及和整体的关系得以明确。
    n. 故事情节,(秘密)计划，密谋,小块地皮 vt. 把…分成小块；划分;绘制；标出 vt. & vi. 密谋
    plot of land 地块；基址
    plot against 暗算；阴谋策划
    plot ratio 容积率；地积比率；建造比率
    main plot 主要情节
sketch 指用图、模型或语言描述来表示某一事物的整体情况。
    sketch map 示意图，草图
    design sketch 设计图
    sketch out v. 概略地叙述；草拟
    sketch in 约略地补充
    rough sketch 草图
     sketch book 素描簿
blueprint 主要指绘制蓝图或制定纲领或规划。这个词引申用来指详细而具体的行动计划。

minor
marginal 指处于边缘，幅度、范围小，故价值或重要性不大。
minor 多指与别的比较后显得不重要，或指较少、较小。
    minor and major
    minor in 辅修；兼修
    minor crime 未成年人犯罪
negligible 指数量小，不重要，微不足道或可忽略不计。
    negligible and valuable
minimal 指最少、最低或最小。

cable
cable
steel wire rope 钢丝绳：由多股钢丝绞合而成的绳索，通常用于吊装、牵引、运输等领域。

yield
农作物
crop 普通用词，侧重指农作物一次收割或一季的收成。
harvest 主要指农作物或水果的收获量，有时也指收割的行为。
yield 指生产物，农作物的总产量。
    high yield 高产；高收益
    yield strength 屈服强度；屈变力；抗屈强度
    crop yield 粮食产量，作物产量；谷物收获量
    yield up 被迫放弃；交出；展现；放纵

fence
围墙栅栏
enclose 指把某物四周围住或封闭起来，使之与外界隔绝。
   enclose the check in envelope
encircle 侧重在某事物周围围成圈状。
envelop 着重指把某个物体完全包起来或整个封起来。
fence 通常指用栅栏栏开或围起来。
surround 普通用词，既可指环绕、围绕，也可指军事上的包围。
barrier
    trade barrier 贸易壁垒
    language barrier n. 语言障碍
    barrier reef 堡礁；堤礁
wall
enclosure 围场，围墙，圈占地；附件；围住，圈起；
railings 栅栏；围栏

spin
旋转
spin
    high spin 高自旋
rotate
    rotate the energy
revolution
gyrate
    vi. 旋转,回旋

stake
桩
stake
pole

arise
站立
arise
On one's feet

pace
走：
walk 最常用词，中性词，指除跑、跳之外所有移步的动作。
stride 着重步子大而且节奏有力，流露出匆忙、烦恼、得意等情绪。
    in stride ◎不影响正常活动地;◎泰然自若地;
    stride over v. 跨过
    hit one's stride 使出干劲
stroll 多指走走停停，步子缓慢，悠闲自得，漫无目的。 nv. 闲逛；漫步；巡回演出
strut 指大摇大摆地走，含过分自信或自高自大意味。
    strutted your dance 炫耀舞姿
pace 指踱步，走步。
    keep pace 并驾齐驱；齐步并进
    set the pace v. 领先；起领头作用；定速度
    off the pace 在第一名之后

resort
重新排序 reorder
`
	d := GetEngScheduleDays(today)
	// 更新联想
	s_association = strings.TrimLeft(s_association, "\n")
	d.SAssociation = s_association
	EngStardict := entity.EngStardict{}
	for _, v := range strings.Split(s_association, "\n\n") {
		word := strings.Split(v, "\n")[0]
		if dao.EngStardict.Ctx(ctx).Where(dao.EngStardict.Columns().Word, word).Scan(&EngStardict); !strings.Contains(EngStardict.Association, v) {
			dao.EngStardict.Ctx(ctx).Where(dao.EngStardict.Columns().Word, word).Update(do.EngStardict{Association: (EngStardict.Association + "\n" + v)})
		}
	}

	newWords := ""
	SWordDictation, distinctList := OperateWordsFromSql(ctx, s_wordsSql, today, &newWords)
	var EngScheduleDays *entity.EngScheduleDays
	dao.EngScheduleDays.Ctx(ctx).Where(dao.EngScheduleDays.Columns().LinkDate, today).Scan(&EngScheduleDays)
	if EngScheduleDays == nil {
		d.SWordsSql = s_wordsSql
		d.SAssociation = s_association
		d.SWordDictation = SWordDictation
		d.WordsSql = distinctList
		dao.EngScheduleDays.Ctx(context.Background()).Insert(d)
	} else {
		if EngScheduleDays.Words != "" {
			newWords = EngScheduleDays.Words + newWords
		}
		if EngScheduleDays.WordsSql != "" {
			distinctList = distinctWordsSql(EngScheduleDays.WordsSql, distinctList) //旧与新融合
		}
		dao.EngScheduleDays.Ctx(ctx).Where(do.EngScheduleDays{LinkDate: today}).Update(do.EngScheduleDays{
			SWordsSql:      s_wordsSql,
			SAssociation:   s_association,
			SWordDictation: SWordDictation,
			Words:          newWords,
			WordsSql:       distinctList,
		})
	}
}

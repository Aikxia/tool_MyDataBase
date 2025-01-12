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
correct 指纠正或改正不正确、不真实或有缺点的东西。
rectify 正式用词，意义较抽象，侧重指彻底改正偏离子正确标准或规则的东西。
remedy 正式用词，通常指在局部范围内进行纠正，尤指对困难或棘手问题的解决。
revise 指通过仔细阅读、反复思考后而进行改正、订正或修订，使趋于完善。
amend 书面语用词。指进行更正或改变，使之更好，符合更高的要求。
`
	isCheckFreq := false

	arr := strings.Split(str, "\n")
	for i := 0; i < len(arr); i++ {
		if arr[i] == "" {
			arr = append(arr[:i], arr[i+1:]...)
			i--
		}
	}

	groups := `学习,,纠正`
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
	// today = "2025-01-01"
	//s_wordsSql中没有s_association中有，则该联想词超出范围，不听写
	s_wordsSql := `
SET @my_list = 'expectation,hope,outlook,prospect,,legacy,heritage,,heir,inherit,successor,,carpet,blanket,rug,,journal,periodical,publication,newspaper,review,press,,examine,inspect,investigate,scan,,amendment,,correct,rectify,remedy,,restrain';
`
	s_association := `
expectation
expectation 指期待某事发生或假设某事能发生，多含揣想的意味。
    in expectation 期望着；意料之中
    expectation value 期待值
    expectation of life 平均寿命；预期寿命（等于life expectancy）
hope 通常指建立在愿望基础上的期待。这种期待有可能发生或实现，但也可能相反。
outlook 多指根据征兆或分析对要发生的事情的愿望或预料。
prospect 与outlook的含义相近，但侧重对成功、利润和舒适生活等方面的期待。
anticipation n.预期，预料；期盼，期望；先现音；
impending adj. 即将发生的;迫在眉睫的

legacy
 legacy
    legacy system 遗留系统
 heritage
 Inheritance
    root:inherit
    inheritance tax [美]遗产税，继承税

heir
heir 继承人
    heir apparent [律]法定继承人，有确定继承权的人
inherit v.继承 
inheritance n.继承物, 遗产
successor 接替的人或事物, 继任者, 继承人
    legal successor 法定继承人；合法继承人

blanket
carpet 指用来铺地板或楼梯的厚实的棉、毛地毯。
    on the carpet 在考虑中；在审议中
    red carpet （迎接贵宾用的）红地毯；隆重的接待
blanket 指厚实的棉、毛织品，用于铺床或披在身上保暖的毛毯。
    rubber blanket 橡胶垫；橡皮布
    wet blanket 扫兴的人；湿毯子；扫兴的事
    electric blanket 电热毯
rug 指小地毯或旅行用的小毛毯。

journal
magazine 指刊登各种文章、小说、诗歌、评议的杂志。
journal 本义为“日报”，现在可指定期发生的周刊、月刊、季刊等或指学术团体出版的刊物、杂志或学报。
    wall street journal 华尔街日报
    journal article 期刊论文；期刊文章
    daily journal 日报
periodical 通常指除日报以外的定期出版刊物。
    periodical inspection 定期检查
publication 指出版物，发行物。
newspaper 一般指每日出版的报纸。
review 多指登载评论性文章或讨论重大事件的文章的刊物。
    judicial review n. 司法审查；复审
    general review 总复习；一般性综述
    book review 书评
press 系报刊总称，也指报界或报业。
    press conference 记者招待会，新闻发布会
    in the press 正在印刷；即将出版
    associated press 美联社
    printing press 印刷机
    press release 新闻稿；通讯稿

examine
examine 最普通用词，可指粗略地查看，也可指仔细观察或调查以确定事物的性质、功能、特点等。
    examine and approve 审批
    examine and verify 审核；审计
inspect 侧重按一定质量标准检查某物，找出不足或不同之处。
investigate 指为发现事实真相或了解掌握情况而进行深入细致的现场考察。
scan 原义是仔细地检查分析，现用于指细看或浏览。

revise
revise vt. 修订, 修改 v. 复习
reformulate v.再制订；换种方式说（或表达）
amendment 修订之处

rectify
correct 指纠正或改正不正确、不真实或有缺点的东西。
rectify 正式用词，意义较抽象，侧重指彻底改正偏离子正确标准或规则的东西。
    rectify
remedy 正式用词，通常指在局部范围内进行纠正，尤指对困难或棘手问题的解决。
    remedy for 补救，解决；对…治疗法
    sovereign remedy ◎灵药；特效药;◎防止各种坏事的万灵方；灵丹妙药;
    folk remedy 偏方
revise 指通过仔细阅读、反复思考后而进行改正、订正或修订，使趋于完善。
amend 书面语用词。指进行更正或改变，使之更好，符合更高的要求。

restrain
restrain
    restrain oneself 自制，约束自己
    restrain from v. 抑制；制止；阻止…去…
control
hold-up
stop
suppression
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
		d.Words = newWords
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

func Test_筛选出范围内词汇(t *testing.T) {
	ctx := context.Background()
	all := []entity.EngStardict{}
	words := `expectation,hope,outlook,prospect,impending,,legacy,heritage,Inheritance,,heir,inherit,inheritance,,carpet,blanket,rug,,journal,periodical,publication,newspaper,review,press,,examine,inspect,investigate,scan,,amendment,,correct,rectify,remedy,amend,,restrain`
	wordsA := strings.Split(words, ",")
	result := ""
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
				break
			}
			if i == len(all)-1 {
				words = strings.Replace(words, v1+",", "", 1)
			}
		}
	}
	println(fmt.Sprintf("SET @my_list = '%s';", words))
	println(fmt.Sprintf("需要建立PrimaryAssociation的词组： '%s';", result))
}

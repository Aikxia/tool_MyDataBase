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

	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
)

var (
	days_to_add []int = []int{1, 2, 3, 5, 8, 13, 21}
)

func Test_将欧路词典意群存入数据库(t *testing.T) {
	str := `
ability 普通用词，指人先天的或学来的各种能力。
capacity 侧重指人的潜在能力，通常不指体力，多指才智，尤指接受与领悟能力。
capability 多用于人，指胜任某项具体工作的能力，也指本身具有、尚未发挥的潜在能力。常与of或for连用。
genius 语气最强，指天赋的高度才能与智力。
talent 着重指人某方面具有可发展和倍养的突出天赋才能，但语意比genius弱。
competence 正式用词，侧重指令人满意的业务能力与水平，达到胜任某项工作等的要求。
faculty 指特殊的才能或智力。

explain 含义广，最普通用词，指把某事向原来不了解、不清楚的人解释明白、说清楚等。
interpret 着重以特殊的知识、经验来解释难理解的事情。
illustrate 多指用实例或插图、图表加以说明。
clarify 指把已发生的事件。情况和现状说清楚。
account 说明某事物如何符合自然法则或逻辑。
`
	arr := strings.Split(str, "\n")

	m := [][]string{}
	// m := make([][]string, 0)
	count := 0
	for i := 0; i < len(arr); i++ {
		if arr[i] == "" {
			m1 := []string{}
			for j := i + 1; j < len(arr); j++ {
				if arr[j] != "" {
					m1 = append(m1, arr[j])
				} else {
					m = append(m, m1)
					i = j - 1
					count++
					break
				}

			}
		}
	}

	groups := `才能，能力
	解释`

	mp := make(map[string][]string)
	arrG := strings.Split(groups, "\n\t")
	for i := 0; i < len(m); i++ {
		mp[arrG[i]] = m[i]
	}

	for k, v := range mp {
		for _, v1 := range v {
			arr := strings.Split(v1, " ")
			value := ""
			if len(arr) == 2 {
				value = arr[1]
			}
			_, err := dao.Sstardict.Ctx(context.Background()).Where(dao.Sstardict.Columns().Sw, arr[0]).Update(do.Sstardict{
				SenseGroupEudic:     k,
				SenseGroupDescEudic: value,
			})
			fmt.Printf("err: %v\n", err)
		}
	}

}

func Test_生成今日单词heidisql数据查询语句(t *testing.T) {

	date_str := time.Now().Format("2006-01-02")
	var results []*entity.SreviewSchedule
	dao.SreviewSchedule.Ctx(context.Background()).WhereGTE(dao.SreviewSchedule.Columns().Day21, date_str).Scan(&results)
	days := []string{}
	for _, v := range results {
		if v.Day1 == date_str || v.Day2 == date_str || v.Day3 == date_str || v.Day5 == date_str || v.Day8 == date_str || v.Day13 == date_str || v.Day21 == date_str {
			days = append(days, fmt.Sprintf("'%s'", v.LinkDate))
		}
	}
	println(fmt.Sprintf("first_meeting_date in (%s)", strings.Join(days, ",")))
}

func Test_生成意群json文件(t *testing.T) {

	// 创建一个嵌套的 map 数据结构
	data := make(map[string]map[string][]string)

	var results []*entity.Sstardict
	dao.Sstardict.Ctx(context.Background()).WhereNotNull(dao.Sstardict.Columns().SenseGroup).Fields("DISTINCT sense_group").Scan(&results)
	for _, v := range results {
		data[v.SenseGroup] = make(map[string][]string)
		var results1 []*entity.Sstardict
		dao.Sstardict.Ctx(context.Background()).Where(dao.Sstardict.Columns().SenseGroup, v.SenseGroup).Fields("DISTINCT sense_group_1,sense_group_2,sense_group").Scan(&results1)
		for _, v1 := range results1 {
			var results2 []*entity.Sstardict
			dao.Sstardict.Ctx(context.Background()).Where(do.Sstardict{SenseGroup: v1.SenseGroup, SenseGroup1: v1.SenseGroup1}).WhereNotNull(dao.Sstardict.Columns().SenseGroup2).
				Fields("DISTINCT sense_group_2").Scan(&results2)
			res := []string{}
			for _, v2 := range results2 {
				res = append(res, v2.SenseGroup2)
			}
			data[v.SenseGroup][v1.SenseGroup1] = res
		}
	}

	var err error
	jsonData, err := json.MarshalIndent(data, "", "  ")
	file, err := os.Create("意群.json")
	defer file.Close()
	_, err = file.Write(jsonData)
	_ = err
}

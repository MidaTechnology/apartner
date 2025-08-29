package party

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"apartner/app/api/internal/svc"
	"apartner/app/api/internal/types"
	"apartner/internal/db/models"
	"apartner/internal/db/query"

	"github.com/zeromicro/go-zero/core/logx"
)

type AiItineraryLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// AI行程规划
func NewAiItineraryLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AiItineraryLogic {
	return &AiItineraryLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AiItineraryLogic) AiItinerary(req *types.AIItineraryReq) (resp *types.AIItineraryResp, err error) {

	uid, ok := l.ctx.Value("uid").(int64)
	if !ok || uid == 0 {
		return nil, &types.ErrUnauthorized
	}

	q := query.Use(l.svcCtx.ApartnerDB)

	party, err := q.WithContext(l.ctx).ApParty.Where(q.ApParty.ID.Eq(req.Id)).First()
	if err != nil {
		return nil, &types.ErrUnavailable
	}

	// 只有主理人可以规划行程
	if party.OwnerID != uid {
		return nil, &types.ErrForbidden
	}

	participants, err := q.WithContext(l.ctx).ApPartyParticipant.Where(q.ApPartyParticipant.PartyID.Eq(req.Id)).Find()
	if err != nil {
		return nil, &types.ErrUnavailable
	}

	itineraryJsonExplanation := "[{\"title\": \"(此项行程的标题, 比如:游览故宫博物馆, 字符串类型)\", \"description\": \"(此项行程的详细描述, 字符串类型)\", \"remark\": \"(其他备注信息, 比如推荐此行程的理由及注意事项, 字符串类型)\", \"start_time\": \"(此项行程的开始时间: '年-月-日 时:分:秒'格式的字符串类型)\", \"end_time\": \"(此项行程的结束时间: '年-月-日 时:分:秒'格式的字符串类型)\" }, {第二段行程}, {第三段行程} ... ]"

	// 组装 prompt
	context := "活动的标题是: " + party.Name + "\n"
	context += "活动的参与人数是: " + fmt.Sprintf("%d\n", len(participants))
	context += "活动的开始时间是: " + fmt.Sprintf("%s\n", party.StartTime.Format("2006-01-02 15:04:05"))
	context += "活动的结束时间是: " + fmt.Sprintf("%s\n", party.EndTime.Format("2006-01-02 15:04:05"))
	context += "活动已知身份信息的参与者及其身份信息: \n"
	for _, p := range participants {
		if p.UserID > 0 {
			user, _ := q.WithContext(l.ctx).ApUser.Where(q.ApUser.ID.Eq(p.UserID)).First()
			if user != nil {
				context += fmt.Sprintf("昵称: %s", user.Name)
				if user.Gender > 0 {
					if user.Gender == 1 {
						context += fmt.Sprintf(", 性别: %s", "男")
					} else {
						context += fmt.Sprintf(", 性别: %s", "女")
					}
				}
				if user.Bio != "" {
					context += fmt.Sprintf(", 个人简介: %s", user.Bio)
				}
				if user.Labels != nil && len(user.GetLabels()) > 0 {
					// 格式化标签, 使用 | 分割
					labels := user.GetLabels()
					labelStr := ""
					for i, label := range labels {
						labelStr += label
						if i < len(labels)-1 {
							labelStr += " | "
						}
					}
					context += fmt.Sprintf(", 自我评价标签: %s", labelStr)
				}
				context += "\n"
			}
		}
	}

	itinerary := party.GetItinerary()
	if itinerary != nil && len(itinerary) > 0 {
		context += "本次活动已有的行程单如下: \n"
		for i, item := range itinerary {
			context += fmt.Sprintf("第%d段行程: 标题: %s, 描述: %s, 备注: %s, 开始时间: %d, 结束时间: %d\n", i+1, item.Title, item.Description, item.Remark, item.StartTime, item.EndTime)
		}
		context += "\n\n"
	}

	prompt := fmt.Sprintf("你是一名旅行行程规划师, 你的任务是根据以下上下文信息为用户提供个性化的行程规划建议:\n\n%s\n\n用户本次提出的要求是:\n\n%s\n\n请根据以上所有相关信息重新生成一份行程规划建议, 需要结合用户需求也要适当考虑参与者自己的偏好, 如要求提到了旅行地点, 也要考虑该地点历史人文以及经典景区必去打卡的景区等信息, 合理的安排行程时间, 劳逸结合, 夜间需要休息, 每个行程项包含标题、描述、备注、开始时间和结束时间五个字段。\n\n请注意: 输出的格式必须严格按照此Json格式输出: %s\n\n", context, req.Text, itineraryJsonExplanation)

	res, err := l.svcCtx.LLM.Call(l.ctx, prompt)

	if err != nil || res == "" {
		logx.Errorf("AI行程规划失败: %v", err)
		return nil, &types.ErrUnavailable
	}

	logx.Infof("AI行程规划原始结果: %s", res)

	type ResultItineraryItem struct {
		Title       string `json:"title"`
		Description string `json:"description"`
		Remark      string `json:"remark"`
		StartTime   string `json:"start_time"`
		EndTime     string `json:"end_time"`
	}

	results := make([]*ResultItineraryItem, 0)
	err = json.Unmarshal([]byte(res), &results)
	if err != nil || len(results) == 0 {
		return nil, &types.ErrUnavailable
	}

	logx.Infof("AI行程规划结果: %+v", results)

	// 转换格式
	itinerary = make([]*models.ApPartyInineraryItem, 0)
	for _, item := range results {
		startTime, _ := time.Parse("2006-01-02 15:04:05", item.StartTime)
		endTime, _ := time.Parse("2006-01-02 15:04:05", item.EndTime)
		itinerary = append(itinerary, &models.ApPartyInineraryItem{
			Title:       item.Title,
			Description: item.Description,
			Remark:      item.Remark,
			StartTime:   startTime.Unix(),
			EndTime:     endTime.Unix(),
		})
	}

	party.SetItinerary(itinerary)

	err = q.WithContext(l.ctx).ApParty.Save(party)

	return &types.AIItineraryResp{}, nil
}

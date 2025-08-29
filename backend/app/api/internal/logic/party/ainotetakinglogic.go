package party

import (
	"context"
	"encoding/json"
	"fmt"

	"apartner/app/api/internal/svc"
	"apartner/app/api/internal/types"
	"apartner/internal/db/models"
	"apartner/internal/db/query"

	"github.com/zeromicro/go-zero/core/logx"
)

type AiNoteTakingLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// AI速记
func NewAiNoteTakingLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AiNoteTakingLogic {
	return &AiNoteTakingLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AiNoteTakingLogic) AiNoteTaking(req *types.AINoteReq) (resp *types.AINoteResp, err error) {

	uid, ok := l.ctx.Value("uid").(int64)
	if !ok || uid == 0 {
		return nil, &types.ErrUnauthorized
	}

	q := query.Use(l.svcCtx.ApartnerDB)

	party, err := q.WithContext(l.ctx).ApParty.Where(q.ApParty.ID.Eq(req.Id)).First()
	if err != nil {
		return nil, &types.ErrUnavailable
	}

	participant, err := q.WithContext(l.ctx).ApPartyParticipant.Where(q.ApPartyParticipant.PartyID.Eq(req.Id), q.ApPartyParticipant.UserID.Eq(uid)).First()
	if err != nil {
		return nil, &types.ErrUnavailable
	}

	participants, err := q.WithContext(l.ctx).ApPartyParticipant.Where(q.ApPartyParticipant.PartyID.Eq(req.Id)).Find()
	if err != nil {
		return nil, &types.ErrUnavailable
	}

	// 组装 prompt
	context := "本次活动的标题是: " + party.Name + "\n"
	context += "本次活动参与者包含(id=name格式): "
	for _, p := range participants {
		if p.UserID > 0 {
			user, _ := q.WithContext(l.ctx).ApUser.Where(q.ApUser.ID.Eq(p.UserID)).First()
			if user != nil {
				p.Name = user.Name
			}
		}
		context += fmt.Sprintf("%d=%s, ", p.ID, p.Name)
	}
	context = context[:len(context)-2] // 去掉最后一个逗号和空格
	context += "\n"

	context = "消费类型包含(id=name): 0=其它, 1=餐饮, 2=酒店, 3=交通, 4=娱乐, 5=服务, 6=礼品\n"

	prompt := fmt.Sprintf("你是一个专业的记账助理, 请根据上下文信息以及用户提供的内容, 提取出一组或多组消费记录对象\n\n 上下文: \n%s \n\n 用户内容: \n%s \n\n请注意: 输出的格式必须严格按照此Json格式输出: \n [{\"title\":\"(尽可能简短的本消费的标题: 字符串类型)\", \"amount\": (本条消费的总金额: float64类型), \"consume_type\":((可选)根据上下文分类本消费的类型id: int类型), \"participant_ids\":[((可选)根据上下文内容判断参与人员的id, 如未提及或无法判断则留空数组 :int64数组类型)], \"remark\":\"((可选)本次消费的备注，一些关于本条消费比较关键的其它信息，需要简短一点: 字符串类型)\"}, {第二组}, {第三组} ... ]", context, req.Text)

	res, err := l.svcCtx.LLM.Call(l.ctx, prompt)

	if err != nil || res == "" {
		logx.Errorf("AI速记失败: %v", err)
		return nil, &types.ErrUnavailable
	}

	logx.Infof("AI速记原始结果: %s", res)

	type result struct {
		Title          string  `json:"title"`
		Amount         float64 `json:"amount"`
		ConsumeType    int64   `json:"consume_type,optional"`
		ParticipantIds []int64 `json:"participant_ids,optional"`
		Remark         string  `json:"remark,optional"`
	}

	results := make([]result, 0)
	err = json.Unmarshal([]byte(res), &results)
	if err != nil || len(results) == 0 {
		return nil, &types.ErrUnavailable
	}

	logx.Infof("AI速记结果: %+v", results)

	// 添加到数据库
	for _, result := range results {
		if result.Amount <= 0 {
			logx.Errorf("invalid consume amount: %v", result)
			continue
		}
		consume := &models.ApPartyConsume{
			PartyID:       party.ID,
			ParticipantID: participant.ID,
			Title:         result.Title,
			ConsumeType:   result.ConsumeType,
			Amount:        result.Amount,
			Remark:        result.Remark,
		}
		if result.ParticipantIds != nil && len(result.ParticipantIds) > 0 {
			consume.SetSplitParticipantIds(result.ParticipantIds)
		}
		if err := q.WithContext(l.ctx).ApPartyConsume.Save(consume); err != nil {
			logx.Errorf("failed to create party consume: %v", err)
		}
	}

	return
}

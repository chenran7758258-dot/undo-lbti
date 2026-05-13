package lovebrain

import (
	"errors"
	"fmt"
	"hash/fnv"
	"math"
	"sort"
	"strings"
)

type Question struct {
	ID       int      `json:"id"`
	Text     string   `json:"text"`
	Extended bool     `json:"extended"`
	Options  []Option `json:"options"`
}

type Option struct {
	Key  string `json:"key"`
	Text string `json:"text"`

	axes          axisScores
	traits        traitScores
	concentration int
}

type AxisResult struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	Stars int    `json:"stars"`
}

type Result struct {
	Code                   string       `json:"code"`
	Diagnosis              string       `json:"diagnosis"`
	Concentration          int          `json:"concentration"`
	DangerLevel            string       `json:"dangerLevel"`
	Summary                string       `json:"summary"`
	AxisResults            []AxisResult `json:"axisResults"`
	Complications          []string     `json:"complications"`
	ClinicalSymptoms       []string     `json:"clinicalSymptoms"`
	RelationshipStrengths  []string     `json:"relationshipStrengths"`
	BlindSpots             []string     `json:"blindSpots"`
	HighRiskTriggers       []string     `json:"highRiskTriggers"`
	Advice                 string       `json:"advice"`
	SelfRescueTasks        []string     `json:"selfRescueTasks"`
	CompletedQuestionCount int          `json:"completedQuestionCount"`
}

type axisScores struct {
	L int
	C int
	F int
	D int
	P int
	B int
	R int
	S int
}

type traitScores struct {
	Overheat   int
	Fantasy    int
	People     int
	Replay     int
	Boundary   int
	SunkCost   int
	FriendMute int
	LowBait    int
	NightPhone int
	ExArchive  int
	Aftercare  int
}

type diagnosisProfile struct {
	Name       string
	Summary    string
	Symptoms   []string
	Strengths  []string
	BlindSpots []string
	Triggers   []string
	Advice     string
}

type traitProfile struct {
	label      string
	tasks      []string
	scenarios  []string
	adviceBits []string
	score      func(traitScores) int
}

type scoredTraitRow struct {
	index int
	score int
	label string
}

var errMissingStandardAnswers = errors.New("missing required standard answers")

var questions = []Question{
	newQuestion(1, false, "当亲密关系里的消息没有及时回复时，你通常会？", "会有些在意，容易先从自己身上找原因", "会留意对方之后有没有解释或补上", "先做自己的事，不让等待占据太多注意力", "默认每个人都有自己的节奏，不把回复速度当成评价标准", traitScores{Overheat: 2, Replay: 2, Boundary: 1}),
	newQuestion(2, false, "对方在深夜突然发来消息，你更可能怎么处理？", "如果自己也想聊，会马上回应", "会先判断对方是不是只是临时需要陪伴", "看自己的状态，累了就第二天再回", "除非有明确事情，否则不在深夜进入情绪沟通", traitScores{NightPhone: 4, LowBait: 2, Boundary: 1}),
	newQuestion(3, false, "朋友提醒你这段关系可能不太稳定时，你会？", "先保护自己的感受，觉得外人未必看得完整", "听进去一部分，但仍想结合自己的观察", "认真复盘朋友看见了什么信号", "把外部提醒纳入判断，不急着为关系辩护", traitScores{FriendMute: 4, Overheat: 1}),
	newQuestion(4, false, "对方突然比平时主动，你通常会？", "会明显开心，也容易提高期待", "开心但会观察这种状态能不能持续", "把它当成一个积极信号，但不急着下结论", "更看重长期稳定，而不是一两次热情", traitScores{LowBait: 3, Fantasy: 2, Replay: 1}),
	newQuestion(5, false, "当一段关系让你感到不稳定时，你倾向于？", "再给一点时间，看看会不会自然变好", "理解对方可能有自己的节奏，但会留意消耗感", "把不稳定当作需要沟通或调整的信号", "如果长期不稳定，会主动拉开距离", traitScores{SunkCost: 3, Aftercare: 1, Boundary: 2}),
	newQuestion(6, false, "对方说最近很忙，你一般会怎么理解？", "会先体谅对方，尽量不增加负担", "可以理解忙，但会看后续是否有主动安排", "接受忙这个事实，同时保留自己的节奏", "忙可以，但长期缺席需要重新评估关系", traitScores{Aftercare: 3, People: 2, Boundary: 1}),
	newQuestion(7, false, "社交平台上的互动差异让你在意时，你会？", "容易忍不住比较自己和别人", "会在意，但通常先放一放再看", "提醒自己社交平台不等于关系全貌", "基本不把点赞、浏览这类行为作为核心证据", traitScores{Replay: 3, Fantasy: 1}),
	newQuestion(8, false, "对方表达欣赏却没有推进关系时，你会？", "会想是不是还差一个合适时机", "会有期待，但也会观察行动是否一致", "把它理解为好感，不直接等同于承诺", "如果关系没有实际推进，就降低投入", traitScores{Fantasy: 3, People: 2, Boundary: 1}),
	newQuestion(9, false, "聊天语气和以前不太一样时，你通常会？", "容易反复琢磨是不是哪里变了", "会注意到，但尽量不只凭一条消息判断", "结合近期行为整体判断", "如果没有明确问题，就不为语气过度消耗", traitScores{Replay: 4, Fantasy: 2}),
	newQuestion(10, false, "对方随口提到未来计划时，你会？", "会自然开始期待那个画面", "会记住，但等实际安排再投入", "把它当作一个可能性，不提前规划太多", "没有时间、地点和行动前，都只当普通聊天", traitScores{Fantasy: 4, LowBait: 1}),
	newQuestion(11, false, "对方临时约你，但你原本有安排时，你会？", "如果很想见，可能会调整自己的安排", "会权衡一下，尽量兼顾双方", "如果不方便，会说明并另约时间", "一般不会为临时邀约打乱重要安排", traitScores{People: 3, Boundary: 3}),
	newQuestion(12, false, "对方情绪不好来找你倾诉时，你通常会？", "会尽量陪到对方状态好一点", "愿意陪伴，但也会留意自己的承受度", "表达支持，同时设定合适的时间边界", "我可以关心，但不会长期承担对方的情绪管理", traitScores{Aftercare: 4, People: 2, NightPhone: 1}),
	newQuestion(13, false, "当对方说你想太多时，你会？", "会怀疑是不是自己确实太敏感", "会不舒服，但先尝试把感受说清楚", "区分事实、感受和对方的回应方式", "如果感受长期被否定，会减少投入", traitScores{People: 3, Boundary: 2}),
	newQuestion(14, false, "你在关系里感到委屈时，第一反应更像？", "先忍一忍，避免把气氛弄僵", "先整理情绪，再找机会表达", "直接说明自己的需求和边界", "如果需要反复委屈自己，会重新判断这段关系", traitScores{People: 3, Boundary: 3}),
	newQuestion(15, false, "如果你总是在等对方，你会？", "继续等一阵，因为自己还在意", "会提醒自己不要只围着对方转", "明确表达时间和期待", "如果等待成了常态，会退出这种节奏", traitScores{SunkCost: 2, People: 2, Boundary: 3}),
	newQuestion(16, false, "关系冷下来之后，你更容易做什么？", "反复回看过去的聊天和细节", "会想起以前好的时刻，但尽量不沉进去", "允许自己难过，同时减少刺激源", "整理情绪后把注意力放回自己的生活", traitScores{Replay: 4, ExArchive: 2}),
	newQuestion(17, false, "看到对方的新动态时，你通常会？", "心里会有波动，忍不住点进去看", "会注意到，但不一定采取行动", "有波动也会提醒自己保持距离", "基本不会让对方动态影响当天状态", traitScores{ExArchive: 4, Replay: 2}),
	newQuestion(18, false, "很久没联系的人突然出现时，你会？", "会想是不是关系还有新的可能", "会有波动，但先看对方来意", "问清楚对方想沟通什么", "不因为突然出现就恢复原来的投入", traitScores{LowBait: 3, Overheat: 2}),
	newQuestion(19, false, "决定放下一段关系时，最难处理的是？", "舍不得曾经想象过的可能", "不甘心自己投入过的时间和情绪", "承认遗憾存在，但不继续投入", "接受结束也是一种保护自己", traitScores{SunkCost: 4, Fantasy: 2}),
	newQuestion(20, false, "整体来说，你在亲密关系里的模式更接近？", "投入很深，也容易反复回想", "会心软，但也在学习保持边界", "会被打动，但更看重长期行动", "重视自由和边界，不轻易交出生活重心", traitScores{Overheat: 2, Replay: 2, People: 1}),
	newQuestion(21, true, "当对方说暂时不想进入关系时，你会？", "觉得可以再等等，看未来会不会变化", "会有一点期待，但也会降低投入", "尊重对方表达，把注意力收回自己", "把这句话当作清晰边界，不再自行加戏", traitScores{Fantasy: 3, SunkCost: 2}),
	newQuestion(22, true, "如果对方只在零散时间联系你，你会？", "仍然会珍惜这些联系", "会回应，但也会观察这种模式是否公平", "认为这不是稳定投入，会降低期待", "不接受自己长期处在别人的碎片时间里", traitScores{NightPhone: 3, LowBait: 3}),
	newQuestion(23, true, "认真表达后，对方回应很敷衍时，你会？", "继续解释，担心对方没理解", "会受伤，但先缓和气氛", "停下来，看对方是否愿意认真沟通", "把敷衍视为信息，不继续单方面输出", traitScores{People: 3, Aftercare: 2}),
	newQuestion(24, true, "对方偶尔释放一点善意时，你会？", "很快恢复期待", "会被安抚到，但提醒自己看整体", "把它视作善意，不直接等同于稳定关系", "善意需要持续行动配合，单次表现不改变判断", traitScores{LowBait: 4, SunkCost: 1}),
	newQuestion(25, true, "发消息前，你通常会？", "编辑很久，希望表达得刚刚好", "会想一下语气是否合适", "问自己发这条消息的真实目的", "如果只是为了确认存在感，就先不发", traitScores{Replay: 2, People: 2, FriendMute: 1}),
	newQuestion(26, true, "面对不确定的关系，你最常做的是？", "从细节里寻找积极信号", "回想对方好的时候来安抚自己", "承认不确定会消耗人，并考虑沟通", "不长期停留在没有答案的关系里", traitScores{Fantasy: 2, Replay: 2, SunkCost: 2}),
	newQuestion(27, true, "面对忽冷忽热的互动，你会？", "热的时候容易重新投入", "冷的时候难受，热的时候缓和", "记录这种模式是否反复出现", "如果模式稳定地不稳定，就选择退出", traitScores{LowBait: 3, Aftercare: 2}),
	newQuestion(28, true, "你最希望测试提醒自己什么？", "不要把想象当作证据", "不要把心软当作义务", "不要用投入证明关系值得", "不要为了关系放弃自己的主体性", traitScores{Fantasy: 2, People: 2, SunkCost: 2, Boundary: 2}),
}
var diagnoses = map[string]diagnosisProfile{
	"L-F-P-R": {"高投入剧情型理想派", "你会主动把关系当成完整叙事来理解，投入真诚而且速度快，越有留白越容易想补全。", []string{"你对情绪与细节很敏锐，能很快捕捉到关系里的温度变化。", "你愿意认真经营一段关系，也会主动制造连接感。", "当感觉很好时，你的投入会明显快于关系本身的推进速度。"}, []string{"共情力强，能让关系迅速升温。", "愿意表达和回应，互动不容易停在表面。"}, []string{"容易让想象先于事实做决定。", "会在关系尚未稳定时提前投入未来感。"}, []string{"暧昧升温", "深夜聊天", "模糊承诺", "社交动态"}, "允许自己心动，但把判断权交给持续行动，而不是瞬时感觉。"},
	"L-F-P-S": {"快速心动型体验派", "你会很快被当下的连接感打动，但也有能力在情绪过去后把自己拉回来。", []string{"你对关系体验很敏感，容易被真实的互动氛围带动。", "你通常不会长期困在情绪里，而是阶段性投入、阶段性收回。", "在高峰情绪里，你会更愿意给关系新的机会。"}, []string{"恢复力不错，愿意尝试新的连接。", "能快速感受到一段关系有没有火花。"}, []string{"峰值情绪时容易高估关系稳定度。", "给机会的频率可能比对方的行动更新更快。"}, []string{"突然热情", "一句关心", "临时邀约"}, "把情绪高峰当成观察期，而不是拍板期。"},
	"L-F-B-R": {"外冷内演型观察者", "你表面很克制，内在却会持续演算关系细节，属于不轻易表态但很认真感受的人。", []string{"你不是轻易表露投入的人，但会在心里保留很多未解释的线索。", "你能同时保持边界和在意，所以往往看起来冷静，实际很耗心力。", "一旦关系里出现不一致，你的内在分析会自动启动。"}, []string{"边界感好，不容易被单次示好带着走。", "能较早觉察互动里的含混地带。"}, []string{"容易被小信号占用注意力。", "如果缺少明确沟通，容易在脑内反复推演。"}, []string{"语气变化", "点赞差异", "含糊表达"}, "把推测和事实拆开看，能让你的洞察力更有用。"},
	"L-F-B-S": {"克制心动型自由派", "你会心动，但很在意保留自我节奏，不愿意因为一段关系过快改变自己的生活结构。", []string{"你喜欢靠近时仍保有自由感。", "你不抗拒关系，只抗拒失去主体性。", "在真正确认可靠之前，你会保留观察距离。"}, []string{"自主性强，能把生活重心握在自己手里。", "不会因为短期热度轻易改写长期安排。"}, []string{"可能因为过于谨慎错过慢热型关系。", "当关系需要更多表达时，你有时会退得太快。"}, []string{"暧昧试探", "偶遇", "氛围升温"}, "保持自由感没有问题，只要别让“防失控”变成“拒绝靠近”。"},
	"L-D-P-R": {"高共情照顾型", "你倾向于先理解别人，再处理自己的感受，关系里往往是最会照顾氛围的那一个。", []string{"你会自动从对方的处境出发理解问题。", "即使关系让你不舒服，你也会先想这是不是对方的难处。", "你很擅长让关系维持运转，但常常因此多承担。"}, []string{"共情力强，沟通时容易让人感到被接住。", "愿意修复关系，不轻易把问题扩大。"}, []string{"容易把理解别人变成消耗自己。", "会在关系失衡时替对方补位太久。"}, []string{"情绪倾诉", "长期冷淡", "无回应"}, "理解别人很好，但你自己的感受也需要被平等放进关系里。"},
	"L-D-P-S": {"温和靠近型协调者", "你擅长在关系里维持体面和流动性，通常会在主动和克制之间找一个比较顺的平衡点。", []string{"你愿意靠近，但不喜欢把关系推得太用力。", "你会权衡双方感受，希望互动自然、不过度打扰。", "当关系暧昧时，你更倾向于温和试探而不是直接摊牌。"}, []string{"分寸感好，不容易制造压迫感。", "能让互动保持柔和、稳定的推进。"}, []string{"为了不破坏氛围，可能把真实需求放得太后。", "该明确表达时，容易选择再等等。"}, []string{"临时邀约", "对方示弱", "关系含糊"}, "温柔可以保留，但关键节点也需要清晰表达。"},
	"L-D-B-R": {"清醒投入型下注者", "你并不是看不见风险，而是在理解风险之后，仍愿意为重要的人或关系多给一点筹码。", []string{"你做决定前通常知道自己在冒什么险。", "你能同时容纳理性判断和真实情感，不是盲目投入。", "问题在于你常常会把“再观察一下”延长得有点久。"}, []string{"兼顾情感和判断，不容易因一时冲动全盘交出。", "能识别问题，只是不会第一时间撤退。"}, []string{"会把止损线一再后移。", "容易高估自己继续承受不确定性的能力。"}, []string{"复联", "忽冷忽热", "关系反复"}, "你可以选择投入，但最好提前写清楚什么时候停。"},
	"L-D-B-S": {"可控心动型玩家", "你有心动能力，也有撤回能力，通常能够在关系推进时维持自己的节奏感。", []string{"你会被吸引，但一般不会因为单一信号彻底失控。", "你对关系保持开放，同时会用观察来校准投入。", "很多时候你是能享受暧昧又不丢边界的人。"}, []string{"弹性高，能在互动中保持判断。", "不容易因为一两次波动彻底改写结论。"}, []string{"偶尔会过于依赖‘我能控制住’的自信。", "当关系慢慢升温时，风险感知可能滞后。"}, []string{"暧昧拉扯", "低成本示好", "临时出现"}, "你的节奏感是优势，别为了短期热度提前解除风控。"},
	"C-F-P-R": {"旧糖回味型收藏家", "你很容易被关系里曾经好的部分影响判断，怀念感在你的关系决策里占比不低。", []string{"你对一段关系的记忆通常带有温度和细节。", "你不一定执着于复合，更可能是难以放掉当时被照亮的体验。", "当现实变淡时，过去的好会在心里反复回放。"}, []string{"能记住关系中真实美好的部分。", "不容易轻易否定一段曾经重要的连接。"}, []string{"可能因为怀念而延迟现实判断。", "过去的好感受容易被带到现在的关系评估里。"}, []string{"旧照片", "共同歌单", "旧动态"}, "承认怀念的价值，但不要让它代替当下判断。"},
	"C-F-P-S": {"温柔戒断型", "你不是没有波动，而是知道自己需要慢慢把注意力从关系里收回来，恢复方式偏柔和。", []string{"你会允许自己难过，而不是强行装作完全没事。", "你知道要收回注意力，只是希望过程别太粗暴。", "你通常会选择减少刺激，而不是一次性切断所有情绪。"}, []string{"自我照顾意识好，恢复方式较平衡。", "不容易因为情绪波动立刻做极端决定。"}, []string{"恢复节奏偏慢，容易在怀念里多停留。", "在情绪脆弱期容易被旧连接重新触发。"}, []string{"旧物触发", "深夜孤独", "突然想起"}, "给自己时间是有效的，但也要给恢复设置边界。"},
	"C-F-B-R": {"细节审计型恋人", "你对互动细节非常敏感，关系里出现不一致时，你会快速捕捉并开始比对。", []string{"你能察觉别人容易忽略的微妙变化。", "这种敏感度让你很难在模糊关系里完全放松。", "一旦数据不一致，你会用很多时间追索原因。"}, []string{"识别风险能力强。", "在关系早期就能看见稳定性问题。"}, []string{"容易过度消耗在细枝末节里。", "会把还未成型的问题分析得太早太深。"}, []string{"语气变化", "回复速度", "细节不一致"}, "你的洞察力很珍贵，但不是每个细节都值得长期占用注意力。"},
	"C-F-B-S": {"氛围质检型观察员", "你既能感受到关系氛围，也会同步检查它有没有现实支撑，是典型的‘感受在线、判断也在线’。", []string{"你不排斥心动，但会看它是否落在行动上。", "你愿意观察一段关系的潜力，而不是只看单点情绪。", "通常在决定投入前，你已经完成了一轮内在质检。"}, []string{"平衡感好，不容易只靠感觉做决定。", "能分辨氛围感和可靠性是不是同一回事。"}, []string{"有时会因为观察太久而降低主动性。", "如果对方表达比较含蓄，你可能判断偏保守。"}, []string{"暧昧升温", "口头未来", "情绪价值"}, "继续看行动，但别让质检标准高到没人进场。"},
	"C-D-P-R": {"责任感过载型", "你理性上知道关系应该平衡，情感上却很容易把维护关系的责任多背一点。", []string{"你常常是关系里最会顾全大局的人。", "别人稍微失衡，你会先思考自己还能怎么调整。", "你的问题通常不是看不见，而是习惯先补位。"}, []string{"稳定、负责，容易成为关系里的支撑点。", "面对问题时有耐心，不轻易逃开。"}, []string{"会在不知不觉中承担超出份额的责任。", "容易把关系质量和自我努力直接绑定。"}, []string{"持续等待", "反复原谅", "朋友提醒"}, "照顾关系不是一个人的工作，平衡也要被你认真对待。"},
	"C-D-P-S": {"理性心软型", "你知道自己需要什么，判断通常不差，但到了具体的人和情境里，仍然会被情感拉动。", []string{"你能讲得清原则，也能看懂风险。", "真正让你摇摆的不是认知不足，而是面对具体连接时的心软。", "你大多数时候清醒，只在关键瞬间容易退一步。"}, []string{"判断力和共情能力并存。", "不容易长期陷在混乱里。"}, []string{"临场执行力可能跟不上事后判断。", "容易在有好感的人面前降低标准。"}, []string{"突然联系", "短暂热情", "情绪低谷"}, "规则不是写给心情好的时候看的，关键时刻更要拿出来用。"},
	"C-D-B-R": {"关系复盘型分析师", "你倾向于用事实、时间线和模式来理解关系，是那种会把问题想得很透的人。", []string{"你不太接受模糊答案，习惯从细节和逻辑里找结论。", "复盘对你来说既是理解方式，也是恢复方式。", "你能从一段关系里提炼经验，但也容易因此停留过久。"}, []string{"总结能力强，能把体验转化成判断。", "比较不容易重复踩同一个坑。"}, []string{"会把已经够清楚的问题继续分析下去。", "有时需要‘停止思考’而不是‘继续推导’。"}, []string{"聊天记录", "时间线", "未解问题"}, "分析到能指导下一步就够了，不必分析到完全没有情绪。"},
	"C-D-B-S": {"独立边界型防火墙", "你重视边界、节奏和主体性，关系需要先通过你的稳定性验证，才会获得更深的进入权限。", []string{"你不会轻易为了关系打乱自己的生活框架。", "你对稳定投入和明确边界有很高敏感度。", "你通常先观察再投入，宁可慢一点也不想失去主体性。"}, []string{"边界清晰，能保护自己的生活重心。", "不容易被低成本信号左右。"}, []string{"有时会让慢热但真诚的人难以接近。", "在需要表达脆弱时，可能显得过于自给自足。"}, []string{"低成本试探", "失联复联", "模糊承诺"}, "边界不需要降低，但可以适度给稳定的人留出靠近空间。"},
}

func Questions() []Question {
	out := make([]Question, len(questions))
	for i, question := range questions {
		out[i] = question
		out[i].Options = append([]Option(nil), question.Options...)
	}
	return out
}

func Score(answers map[int]string) (Result, error) {
	if err := validateStandardAnswers(answers); err != nil {
		return Result{}, err
	}

	var axes axisScores
	var traits traitScores
	var totalConcentration int
	var completed int

	for _, question := range questions {
		answer, ok := answers[question.ID]
		if !ok {
			continue
		}
		option, err := optionByKey(question, answer)
		if err != nil {
			return Result{}, err
		}
		axes = addAxes(axes, option.axes)
		traits = addTraits(traits, option.traits)
		totalConcentration += option.concentration
		completed++
	}

	if completed == 0 {
		return Result{}, errors.New("no answers supplied")
	}

	code := strings.Join([]string{
		pickLetter(axes.L, axes.C, "L", "C"),
		pickLetter(axes.F, axes.D, "F", "D"),
		pickLetter(axes.P, axes.B, "P", "B"),
		pickLetter(axes.R, axes.S, "R", "S"),
	}, "-")

	profile, ok := diagnoses[code]
	if !ok {
		return Result{}, fmt.Errorf("no diagnosis configured for code %s", code)
	}

	concentration := int(math.Round(float64(totalConcentration) / float64(completed)))
	danger := dangerLevel(concentration)
	fp := answerFingerprint(answers)
	complications, _, _ := selectComplicationsAndTasks(traits, fp)

	return Result{
		Code:                   code,
		Diagnosis:              profile.Name,
		Concentration:          concentration,
		DangerLevel:            danger,
		Summary:                profile.Summary,
		AxisResults:            axisResults(axes),
		Complications:          complications,
		ClinicalSymptoms:       profile.Symptoms,
		RelationshipStrengths:  profile.Strengths,
		BlindSpots:             profile.BlindSpots,
		HighRiskTriggers:       typeHighRiskTriggers(code, profile, fp),
		Advice:                 typeSelfAdvice(code, profile, fp),
		SelfRescueTasks:        typeSelfRescueTasks(code, fp),
		CompletedQuestionCount: completed,
	}, nil
}

func newQuestion(id int, extended bool, text string, a string, b string, c string, d string, focus traitScores) Question {
	return Question{
		ID:       id,
		Text:     text,
		Extended: extended,
		Options: []Option{
			{
				Key:           "A",
				Text:          a,
				axes:          axisScores{L: 3, F: 3, P: 3, R: 3},
				traits:        addTraits(traitScores{Overheat: 4, Fantasy: 3, People: 3, Replay: 3, Boundary: 3, SunkCost: 2, FriendMute: 2, LowBait: 2}, scaleTraits(focus, 3)),
				concentration: 100,
			},
			{
				Key:           "B",
				Text:          b,
				axes:          axisScores{L: 2, F: 2, P: 2, R: 2, S: 1},
				traits:        addTraits(traitScores{Overheat: 3, Fantasy: 2, People: 2, Replay: 3, Boundary: 2, SunkCost: 2, FriendMute: 1, LowBait: 1}, scaleTraits(focus, 2)),
				concentration: 72,
			},
			{
				Key:           "C",
				Text:          c,
				axes:          axisScores{C: 2, D: 3, B: 2, S: 2, L: 1},
				traits:        addTraits(traitScores{Overheat: 1, Fantasy: 1, Replay: 1, Boundary: 1}, scaleTraits(focus, 1)),
				concentration: 35,
			},
			{
				Key:           "D",
				Text:          d,
				axes:          axisScores{C: 3, D: 3, B: 3, S: 3},
				traits:        traitScores{},
				concentration: 8,
			},
		},
	}
}

func validateStandardAnswers(answers map[int]string) error {
	for _, question := range questions {
		if question.Extended {
			continue
		}
		if _, ok := answers[question.ID]; !ok {
			return errMissingStandardAnswers
		}
	}
	return nil
}

func optionByKey(question Question, key string) (Option, error) {
	normalised := strings.ToUpper(strings.TrimSpace(key))
	for _, option := range question.Options {
		if option.Key == normalised {
			return option, nil
		}
	}
	return Option{}, fmt.Errorf("unknown option %q for question %d", key, question.ID)
}

func pickLetter(first int, second int, firstLetter string, secondLetter string) string {
	if first > second {
		return firstLetter
	}
	return secondLetter
}

func axisResults(scores axisScores) []AxisResult {
	return []AxisResult{
		{Key: "overheat", Label: "上头指数", Stars: stars(scores.L, scores.C)},
		{Key: "fantasy", Label: "脑补指数", Stars: stars(scores.F, scores.D)},
		{Key: "people", Label: "讨好指数", Stars: stars(scores.P, scores.B)},
		{Key: "replay", Label: "复盘指数", Stars: stars(scores.R, scores.S)},
	}
}

func stars(riskSide int, safeSide int) int {
	total := riskSide + safeSide
	if total == 0 {
		return 0
	}
	return int(math.Round(float64(riskSide) / float64(total) * 5))
}

func dangerLevel(score int) string {
	switch {
	case score <= 24:
		return "恋爱脑抗体阳性"
	case score <= 44:
		return "轻微上头，可自行代谢"
	case score <= 64:
		return "间歇性清醒，偶尔掉线"
	case score <= 79:
		return "CPU 升温，建议远离聊天框"
	case score <= 92:
		return "CPU 冒烟，闺蜜建议介入"
	default:
		return "恋爱脑 ICU，手机建议托管"
	}
}

func answerFingerprint(answers map[int]string) uint64 {
	ids := make([]int, 0, len(answers))
	for id := range answers {
		ids = append(ids, id)
	}
	sort.Ints(ids)
	h := fnv.New64a()
	for _, id := range ids {
		_, _ = fmt.Fprintf(h, "%d:%s|", id, strings.ToUpper(strings.TrimSpace(answers[id])))
	}
	return h.Sum64()
}

func selectComplicationsAndTasks(scores traitScores, fp uint64) ([]string, []string, []scoredTraitRow) {
	scored := make([]scoredTraitRow, 0, len(traitProfiles))
	for index := range traitProfiles {
		value := traitProfiles[index].score(scores)
		if value <= 0 {
			continue
		}
		scored = append(scored, scoredTraitRow{
			index: index,
			score: value,
			label: traitProfiles[index].label,
		})
	}

	if len(scored) == 0 {
		return []string{"恋爱脑抗体稳定"}, []string{"保持当前边界，不给低成本暧昧开绿色通道。"}, nil
	}

	sort.SliceStable(scored, func(i, j int) bool {
		if scored[i].score == scored[j].score {
			return scored[i].index < scored[j].index
		}
		return scored[i].score > scored[j].score
	})

	limit := 3
	if len(scored) < limit {
		limit = len(scored)
	}

	complications := make([]string, 0, limit)
	tasks := make([]string, 0, limit)
	for _, item := range scored[:limit] {
		tp := traitProfiles[item.index]
		complications = append(complications, item.label)
		ti := int((fp + uint64(item.index*7+item.score)) % uint64(len(tp.tasks)))
		tasks = append(tasks, tp.tasks[ti])
	}
	return complications, tasks, scored
}

func addAxes(left axisScores, right axisScores) axisScores {
	return axisScores{
		L: left.L + right.L,
		C: left.C + right.C,
		F: left.F + right.F,
		D: left.D + right.D,
		P: left.P + right.P,
		B: left.B + right.B,
		R: left.R + right.R,
		S: left.S + right.S,
	}
}

func addTraits(left traitScores, right traitScores) traitScores {
	return traitScores{
		Overheat:   left.Overheat + right.Overheat,
		Fantasy:    left.Fantasy + right.Fantasy,
		People:     left.People + right.People,
		Replay:     left.Replay + right.Replay,
		Boundary:   left.Boundary + right.Boundary,
		SunkCost:   left.SunkCost + right.SunkCost,
		FriendMute: left.FriendMute + right.FriendMute,
		LowBait:    left.LowBait + right.LowBait,
		NightPhone: left.NightPhone + right.NightPhone,
		ExArchive:  left.ExArchive + right.ExArchive,
		Aftercare:  left.Aftercare + right.Aftercare,
	}
}

func scaleTraits(scores traitScores, factor int) traitScores {
	return traitScores{
		Overheat:   scores.Overheat * factor,
		Fantasy:    scores.Fantasy * factor,
		People:     scores.People * factor,
		Replay:     scores.Replay * factor,
		Boundary:   scores.Boundary * factor,
		SunkCost:   scores.SunkCost * factor,
		FriendMute: scores.FriendMute * factor,
		LowBait:    scores.LowBait * factor,
		NightPhone: scores.NightPhone * factor,
		ExArchive:  scores.ExArchive * factor,
		Aftercare:  scores.Aftercare * factor,
	}
}

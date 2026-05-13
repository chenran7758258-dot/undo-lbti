# 恋爱脑体检中心 Design

## Goal

Build a lightweight, shareable “恋爱脑版 MBTI” experience inside `undo`: a personality-style test that asks users realistic relationship-scenario questions, generates a toxic-funny “恋爱脑体检报告”, and gives small self-rescue tasks that help users avoid impulsive contact.

The product should feel like a pseudo-serious relationship assessment wrapped in internet meme humor: the questions should feel real and relatable, while the result report should feel like a闺蜜 group chat holding a medical-style hearing.

## Product Name

Working title: `恋爱脑体检中心`

Tagline options:

- `测测你是哪种上头品种`
- `20 题查出你的恋爱脑病灶`
- `结果仅供娱乐，但建议认真挨骂`

## Audience

The audience is people who:

- Know they sometimes get too emotionally invested in ambiguous or unstable relationships.
- Enjoy MBTI-like identity tests, meme personality labels, and shareable result cards.
- Want to laugh at themselves without being moralized at.
- May benefit from tiny, practical “don’t text them yet” interventions after the test.

## Experience Principles

- **Questions feel real:** The quiz should use common relationship scenes: delayed replies, late-night messages, vague promises, unclear status, emotional labor, and friends warning the user.
- **Results do the roasting:** The quiz options should stay mostly grounded. The result page carries the heavier毒舌梗感.
- **Pseudo-complex, not clinically serious:** The scoring system should look layered and diagnostic, but the product should clearly be entertainment and self-reflection, not mental-health diagnosis.
- **Shareable identity:** The 16 final types should feel collectible. Users should want to compare their code and diagnosis with friends.
- **Self-rescue, not self-help homework:** Tasks should be small, funny, and doable within a day.

## Product Flow

### 1. Landing

The landing page introduces the test as a “恋爱脑体检”.

Primary CTA:

- `开始体检`

Supporting copy:

- `约 3 分钟，结果仅供娱乐和自救。`
- `题目不负责治好你，但可能负责把你骂醒。`

### 2. Standard Test

The default test has 20 questions.

Each question has four options. Options should map to the four personality dimensions and hidden scoring dimensions, but those mechanics are not shown to users.

### 3. Optional Extended Test

After the 20-question test, users can optionally answer 8 extra questions.

CTA:

- `我要测得更准一点`

The extended test does not replace the standard result. It refines:

- 恋爱脑浓度
- 并发症
- 复诊建议
- 今日自救任务

### 4. Result Report

The result page is a complete report first, not only a small share card.

Modules:

1. `恋爱脑体检报告`
2. 编号 / 诊断 / 恋爱脑浓度 / 危险等级
3. 四维检测结果
4. 并发症
5. 临床症状
6. 高危诱因
7. 复诊建议
8. 今日自救任务
9. Actions: save/share result, retake test, and enter the existing `赛博清醒锤` flow

### 5. Self-Rescue Continuation

The result page should include a button for the user’s next likely impulse:

- `我又想找 TA 了`

This should route to or reveal the existing `undo` hammer experience, preserving the connection between the test and the original “interrupt impulsive texting” product.

## Type System

The test uses four axes and generates 16 collectible result types.

### Axis 1: L / C

- `L`: Love-drunk / 上头型
- `C`: Cool-headed / 清醒型

### Axis 2: F / D

- `F`: Fantasy / 脑补型
- `D`: Data / 证据型

### Axis 3: P / B

- `P`: Please / 讨好型
- `B`: Boundary / 边界型

### Axis 4: R / S

- `R`: Replay / 复盘型
- `S`: Stop / 止损型

## Final 16 Diagnoses

| Code | Diagnosis |
| --- | --- |
| `L-F-P-R` | 自我攻略型舔狗编剧 |
| `L-F-P-S` | 闪现式恋爱脑野怪 |
| `L-F-B-R` | 嘴硬脑补型忍者 |
| `L-F-B-S` | 尊严试用版暗恋犯 |
| `L-D-P-R` | 情绪售后终身会员 |
| `L-D-P-S` | 体面倒贴型冤种 |
| `L-D-B-R` | 清醒下注型赌狗 |
| `L-D-B-S` | 低配海王防沉迷版 |
| `C-F-P-R` | 过期糖精续命患者 |
| `C-F-P-S` | 戒断失败型前任遗孀 |
| `C-F-B-R` | 恋爱显微镜杠精 |
| `C-F-B-S` | 暧昧质检员 |
| `C-D-P-R` | 尊严花呗分期用户 |
| `C-D-P-S` | 理性掉线型清醒废物 |
| `C-D-B-R` | 情感法医型复盘怪 |
| `C-D-B-S` | 冷血恋爱防火墙 |

## Scoring Design

The scoring should feel more complex than a simple A/B/C/D tally.

### Primary Code

Each answer contributes to one or more of the four axes:

- `L/C`
- `F/D`
- `P/B`
- `R/S`

The higher side of each axis forms the user’s final code.

### Love-Brain Concentration

The result includes a `0–100` score called `恋爱脑浓度`.

It should combine hidden sub-scores:

- 上头倾向
- 脑补投射
- 讨好代偿
- 复盘成瘾
- 边界缺口
- 沉没成本
- 朋友劝阻免疫
- 低成本被钓体质

This score should not be a direct count of the final code. A user can be `C` on one axis but still have a high concentration if their hidden risk dimensions are high.

### Danger Levels

| Score | Danger Level |
| --- | --- |
| `0–24` | 恋爱脑抗体阳性 |
| `25–44` | 轻微上头，可自行代谢 |
| `45–64` | 间歇性清醒，偶尔掉线 |
| `65–79` | CPU 升温，建议远离聊天框 |
| `80–92` | CPU 冒烟，闺蜜建议介入 |
| `93–100` | 恋爱脑 ICU，手机建议托管 |

### Complications

The report should show 2–4 `并发症` based on the highest hidden sub-scores.

Candidate complications:

- 尊严余额不足
- 聊天记录法医化
- 朋友劝阻免疫
- 烂尾楼续贷倾向
- 低成本被钓体质
- 自动合理化对方冷淡
- 深夜手机高危依赖
- 前任动态考古成瘾
- 情绪售后过载

## Standard 20-Question Test

1. TA 三小时没回你，你第一反应是？
   - A. 有点不安，开始想是不是自己说错话
   - B. 反复打开聊天框，看有没有新消息
   - C. 告诉自己先忙自己的事
   - D. 不回就不回，我也有自己的生活

2. TA 半夜发来一句“睡了吗”，你会？
   - A. 秒回，怕错过这次聊天
   - B. 犹豫一下，但还是回了
   - C. 看情况，没精神就明天回
   - D. 这个点找我，最好真有事

3. 朋友劝你别太上头，你通常会？
   - A. 觉得她不懂你们之间的感觉
   - B. 表面同意，心里还是想再看看
   - C. 认真想想她为什么这么说
   - D. 直接把朋友的话设为手机壁纸

4. TA 突然比平时热情，你会？
   - A. 立刻觉得你们还有戏
   - B. 开心，但忍不住反复回味
   - C. 观察这种热情能不能持续
   - D. 一次热情不代表售后合格

5. 明知道关系不稳定，你最容易怎么想？
   - A. 可能再坚持一下就好了
   - B. TA 也许只是还没准备好
   - C. 不稳定本身就是信号
   - D. 我不是情感维修站

6. TA 说“最近有点忙”，你会？
   - A. 先心疼 TA，怕自己打扰
   - B. 自动帮 TA 找很多理由
   - C. 看 TA 忙完后有没有补偿行动
   - D. 忙可以，长期冷淡不行

7. TA 给别人点赞，没给你点赞，你会？
   - A. 忍不住开始比较和猜测
   - B. 假装没看到，但心里记账
   - C. 有点在意，但不立刻下结论
   - D. 点赞不是亲密关系 KPI

8. TA 说“你很好”，但没有推进关系，你觉得？
   - A. TA 可能只是有顾虑
   - B. 我是不是还不够特别
   - C. 这句话有点像缓冲垫
   - D. 翻译：你很好，但我不负责

9. 聊天里一个语气变化，你会？
   - A. 反复分析是不是哪里不对
   - B. 截图问朋友“这是什么意思”
   - C. 先不急，结合后续行为看
   - D. 一个语气词不配开庭

10. TA 随口说“以后一起去”，你会？
    - A. 已经开始期待那个以后
    - B. 默默记住，等 TA 再提
    - C. 真约时间再当真
    - D. 口头未来不计入恋爱资产

11. TA 临时约你，但你原本有安排，你会？
    - A. 立刻改自己的安排
    - B. 很想去，纠结后大概率答应
    - C. 看重要程度，能协调再说
    - D. 临时召唤失败，请重新预约

12. TA 情绪不好找你倾诉，你会？
    - A. 不管多晚都陪着
    - B. 怕 TA 难过，不太敢结束话题
    - C. 陪一会儿，但也照顾自己的状态
    - D. 我可以关心，但不接 24 小时客服

13. TA 说你“想太多”，你会？
    - A. 立刻怀疑是不是自己太敏感
    - B. 表面说没事，心里更难受
    - C. 试着说明自己的感受
    - D. 谁制造不安，谁别装质检员

14. 你在这段关系里感到委屈，第一反应是？
    - A. 再忍忍，也许会变好
    - B. 先反省是不是自己要求太多
    - C. 找机会表达自己的需求
    - D. 委屈不是恋爱赠品

15. TA 总让你等，你会？
    - A. 等，毕竟自己喜欢
    - B. 边等边生气，但最后还是原谅
    - C. 明确告诉 TA 我的时间也重要
    - D. 爱情可以迟到，我不陪跑

16. 分开或冷淡后，你最容易做什么？
    - A. 反复看聊天记录
    - B. 听以前有关的歌或看旧照片
    - C. 允许自己难过，但减少刺激源
    - D. 清库存，关后台，重启人生

17. 看到 TA 的新动态，你会？
    - A. 心里立刻有波动，忍不住点进去
    - B. 假装路过，其实看好几遍
    - C. 有波动，但尽量不行动
    - D. 动态不是圣旨，不必接旨

18. TA 很久没联系又突然出现，你会？
    - A. 立刻觉得也许还有机会
    - B. 激动，但装作很冷静
    - C. 先问清楚 TA 的来意
    - D. 诈尸不等于复活

19. 决定放下时，你最难接受的是？
    - A. 舍不得幻想里的未来
    - B. 不甘心自己投入了那么多
    - C. 接受沉没成本，慢慢撤退
    - D. 不给烂尾楼继续还贷

20. 如果总结你的恋爱状态，更像？
    - A. 经常上头，事后复盘
    - B. 明明清醒，但还是会心软
    - C. 会心动，但也会观察
    - D. 心动可以，倒贴不行

## Optional 8-Question Extended Test

21. TA 说“我现在不想谈恋爱”，你会？
    - A. 觉得自己可以等到 TA 想谈
    - B. 觉得自己可能会成为例外
    - C. 尊重字面意思，降低期待
    - D. 不想谈恋爱但想暧昧的人，建议自助结账

22. TA 只在无聊或深夜时找你，你会？
    - A. 至少 TA 还会想到我
    - B. 明知道不稳定，但还是会回
    - C. 觉得这不是稳定投入
    - D. 本人不接待碎片时间客户

23. 你发出一段认真表达后，TA 只回“嗯嗯”，你会？
    - A. 继续解释，怕 TA 没懂
    - B. 很受伤，但还想缓和气氛
    - C. 停下来，看 TA 是否愿意认真沟通
    - D. 我的长文不接受自动回复

24. TA 偶尔给一点甜头，你会？
    - A. 立刻恢复期待
    - B. 知道不够，但还是被安抚到
    - C. 看整体行为，不只看甜头
    - D. 一颗糖不能抵三个月欠费

25. 你想发消息给 TA 前，通常会？
    - A. 编辑很久，想显得自然
    - B. 找朋友帮忙看语气
    - C. 问自己发这条是为了什么
    - D. 不给冷漠甲方交方案

26. TA 让你觉得“不确定”，你最常做的是？
    - A. 从细节里找希望
    - B. 反复回忆 TA 好的时候
    - C. 承认不确定本身会消耗我
    - D. 不确定不是悬疑剧，不追更

27. 如果 TA 对你忽冷忽热，你会？
    - A. 热的时候立刻被拉回去
    - B. 冷的时候难受，热的时候原谅
    - C. 记录这种模式是否重复
    - D. 冷热交替是空调，不是爱情

28. 你最需要被提醒的一句话是？
    - A. 别把幻想当证据
    - B. 别把心软当深情
    - C. 别把投入当理由
    - D. 别把自己当赠品

## Result Report Template

```text
恋爱脑体检报告

编号：L-D-P-R
诊断：情绪售后终身会员
恋爱脑浓度：89/100
危险等级：CPU 冒烟，闺蜜建议介入（深夜客服排班中）

检测结果：
- 上头指数：★★★★☆
- 脑补指数：★★★☆☆
- 讨好指数：★★★★★
- 复盘指数：★★★★☆

并发症：
- 尊严余额不足
- 朋友劝阻免疫
- 自动合理化对方冷淡

临床症状：
你不是不知道 TA 不稳定，你是太擅长替别人写免责声明。
TA 消失叫“忙”，冷淡叫“慢热”，不负责叫“受过伤”。

高危诱因：
深夜聊天 / 忽冷忽热 / 前任诈尸 / 朋友圈考古

复诊建议：
未来 24 小时内，不建议主动发起“你在干嘛”类高危操作。

今日自救任务：
1. 把 TA 的聊天框移出置顶
2. 24 小时内不主动发起对话
3. 想发消息时，先点一次赛博清醒锤
```

## Self-Rescue Task Library

Tasks should be assigned from the highest hidden sub-scores. Each result should show 1–3 tasks.

| Trigger | Task |
| --- | --- |
| 尊严余额不足 | 24 小时内不主动发起对话。 |
| 聊天记录法医化 | 今天不翻旧聊天记录，想翻时截图给朋友拦截。 |
| 朋友劝阻免疫 | 找一个朋友复述现状，只听不辩解。 |
| 低成本被钓体质 | 对方下一次低成本示好，不立刻回应，延迟 30 分钟。 |
| 烂尾楼续贷倾向 | 写下 TA 最近 3 个实际行动，不写幻想。 |
| 情绪售后过载 | 对方倾诉超过 30 分钟时，练习结束对话。 |
| 深夜手机高危依赖 | 晚上 11 点后不打开聊天框。 |
| 前任动态考古成瘾 | 取消关注或隐藏动态 24 小时，先做短期隔离。 |

## Local State

The MVP can continue using browser `localStorage` only.

Suggested state fields:

- `loveBrainAnswers`
- `loveBrainExtendedAnswers`
- `loveBrainResult`
- `loveBrainCompletedAt`
- `loveBrainSavedReports`
- existing `undo` hammer state remains separate

No backend persistence, login, or external analytics are required for MVP.

## Error Handling

- If the user leaves mid-test, preserve progress locally.
- If answers are incomplete, keep the result CTA disabled and show which question is missing.
- If extended-test answers are incomplete, allow the user to skip and keep the standard result.
- If image/share generation fails, keep the text report visible and provide a retry button.
- If `localStorage` is unavailable, let the test run in memory and warn that progress will not be saved.

## Accessibility

- The full test must work by keyboard.
- Each option should be a real button or radio control.
- Result content should be readable as text, not only rendered into an image.
- Animations should respect reduced-motion preferences.
- The product should avoid presenting the result as clinical diagnosis.

## Testing Plan

- Unit-test scoring with known answer sets that produce each of the 16 result codes.
- Unit-test concentration score boundaries and danger-level mapping.
- Unit-test complication selection by hidden sub-score.
- Unit-test self-rescue task selection.
- Browser-test the full 20-question flow, optional 8-question flow, retake flow, and route into the existing hammer experience.
- Smoke-test localStorage resume behavior.

## Out of Scope for MVP

- User accounts
- Cloud-stored results
- Real clinical, psychological, or relationship-health claims
- AI-generated individualized diagnosis
- Social feed or public leaderboard
- Multi-language support

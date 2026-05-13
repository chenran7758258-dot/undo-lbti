package lovebrain

import (
	"strings"
	"testing"
)

func TestQuestionsIncludeStandardAndExtendedSets(t *testing.T) {
	questions := Questions()
	if len(questions) != 28 {
		t.Fatalf("expected 28 questions, got %d", len(questions))
	}
	if questions[0].ID != 1 || questions[19].ID != 20 || questions[27].ID != 28 {
		t.Fatalf("unexpected question ids: first=%d twentieth=%d last=%d", questions[0].ID, questions[19].ID, questions[27].ID)
	}
	if questions[0].Extended {
		t.Fatal("expected question 1 to be standard")
	}
	if !questions[20].Extended {
		t.Fatal("expected question 21 to be extended")
	}
}

func TestAllAAnswersProduceHighRiskSelfScriptType(t *testing.T) {
	answers := make(map[int]string)
	for _, question := range Questions() {
		answers[question.ID] = "A"
	}

	result, err := Score(answers)
	if err != nil {
		t.Fatalf("score all A answers: %v", err)
	}

	if result.Code != "L-F-P-R" {
		t.Fatalf("expected L-F-P-R, got %s", result.Code)
	}
	if result.Diagnosis != "高投入剧情型理想派" {
		t.Fatalf("unexpected diagnosis %q", result.Diagnosis)
	}
	if result.Concentration < 93 {
		t.Fatalf("expected ICU concentration, got %d", result.Concentration)
	}
	if result.DangerLevel != "恋爱脑 ICU，手机建议托管" {
		t.Fatalf("unexpected danger level %q", result.DangerLevel)
	}
	if len(result.Complications) < 2 {
		t.Fatalf("expected multiple complications, got %#v", result.Complications)
	}
}

func TestReadableReportCopyForHighRiskType(t *testing.T) {
	answers := make(map[int]string)
	for _, question := range Questions() {
		answers[question.ID] = "A"
	}

	result, err := Score(answers)
	if err != nil {
		t.Fatalf("score all A answers: %v", err)
	}

	if len(result.HighRiskTriggers) < 4 {
		t.Fatalf("expected readable trigger scenes, got %#v", result.HighRiskTriggers)
	}
	if !strings.Contains(result.HighRiskTriggers[0], "你很容易") {
		t.Fatalf("expected trigger copy to read like a scene, got %q", result.HighRiskTriggers[0])
	}
	if !strings.Contains(result.Advice, "你不是不能心动") {
		t.Fatalf("expected readable advice paragraph, got %q", result.Advice)
	}
	if len(result.SelfRescueTasks) != 3 {
		t.Fatalf("expected 3 readable tasks, got %#v", result.SelfRescueTasks)
	}
	if !strings.Contains(result.SelfRescueTasks[0], "今天") && !strings.Contains(result.SelfRescueTasks[0], "下次") {
		t.Fatalf("expected task to sound like a concrete prompt, got %q", result.SelfRescueTasks[0])
	}
}

func TestAllDAnswersProduceClearBoundaryType(t *testing.T) {
	answers := make(map[int]string)
	for _, question := range Questions() {
		answers[question.ID] = "D"
	}

	result, err := Score(answers)
	if err != nil {
		t.Fatalf("score all D answers: %v", err)
	}

	if result.Code != "C-D-B-S" {
		t.Fatalf("expected C-D-B-S, got %s", result.Code)
	}
	if result.Diagnosis != "独立边界型防火墙" {
		t.Fatalf("unexpected diagnosis %q", result.Diagnosis)
	}
	if result.Concentration > 24 {
		t.Fatalf("expected low concentration, got %d", result.Concentration)
	}
	if result.DangerLevel != "恋爱脑抗体阳性" {
		t.Fatalf("unexpected danger level %q", result.DangerLevel)
	}
}

func TestStandardAnswersCanScoreWithoutExtendedSet(t *testing.T) {
	answers := make(map[int]string)
	for _, question := range Questions() {
		if !question.Extended {
			answers[question.ID] = "C"
		}
	}

	result, err := Score(answers)
	if err != nil {
		t.Fatalf("score standard answers: %v", err)
	}
	if result.CompletedQuestionCount != 20 {
		t.Fatalf("expected 20 completed questions, got %d", result.CompletedQuestionCount)
	}
}

func TestScoreRejectsMissingRequiredAnswers(t *testing.T) {
	_, err := Score(map[int]string{1: "A"})
	if err == nil {
		t.Fatal("expected missing answers to fail")
	}
}

func TestScoreRejectsUnknownOptions(t *testing.T) {
	answers := make(map[int]string)
	for _, question := range Questions() {
		if !question.Extended {
			answers[question.ID] = "A"
		}
	}
	answers[3] = "Z"

	_, err := Score(answers)
	if err == nil {
		t.Fatal("expected unknown option to fail")
	}
}

func TestAnswerFingerprintStable(t *testing.T) {
	answers := map[int]string{1: "A", 2: "B", 3: "C"}
	a := answerFingerprint(answers)
	b := answerFingerprint(answers)
	if a != b {
		t.Fatalf("expected stable fingerprint, got %d vs %d", a, b)
	}
}

func TestAnswerFingerprintChangesWithDifferentAnswers(t *testing.T) {
	base := make(map[int]string)
	for _, question := range Questions() {
		base[question.ID] = "A"
	}
	alt := make(map[int]string)
	for id, v := range base {
		alt[id] = v
	}
	alt[5] = "D"

	if answerFingerprint(base) == answerFingerprint(alt) {
		t.Fatal("expected fingerprint to differ when an answer changes")
	}
}

func TestSameTypeDifferentAnswersVariesReportSections(t *testing.T) {
	a := make(map[int]string)
	for _, question := range Questions() {
		a[question.ID] = "A"
	}
	b := make(map[int]string)
	for _, question := range Questions() {
		b[question.ID] = "A"
	}
	b[12] = "B"
	b[17] = "C"

	ra, err := Score(a)
	if err != nil {
		t.Fatalf("score a: %v", err)
	}
	rb, err := Score(b)
	if err != nil {
		t.Fatalf("score b: %v", err)
	}
	if ra.Code != rb.Code {
		t.Fatalf("expected same type code for test setup, got %s vs %s", ra.Code, rb.Code)
	}
	if ra.Advice == rb.Advice {
		t.Fatal("expected advice to differ when answers differ but type matches")
	}
	sameTasks := strings.Join(ra.SelfRescueTasks, "|") == strings.Join(rb.SelfRescueTasks, "|")
	sameTriggers := strings.Join(ra.HighRiskTriggers, "|") == strings.Join(rb.HighRiskTriggers, "|")
	if sameTasks && sameTriggers {
		t.Log("note: tasks and triggers collided for this fingerprint pair; advice still varied")
	}
}

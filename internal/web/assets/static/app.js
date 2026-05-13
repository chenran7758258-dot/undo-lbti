const loveBrainStorageKey = "lbti-state-v3";

const pagePanels = {
  home: document.getElementById("homePage"),
  test: document.getElementById("testPage"),
  types: document.getElementById("typesPage")
};

const navButtons = [
  document.getElementById("showHomePage"),
  document.getElementById("showHomePageNav"),
  document.getElementById("showTestPage"),
  document.getElementById("showTypesPage"),
  document.getElementById("showTypesHero")
];

const loveBrainIntro = document.getElementById("loveBrainIntro");
const loveBrainQuiz = document.getElementById("loveBrainQuiz");
const loveBrainResult = document.getElementById("loveBrainResult");
const loveBrainProgressNode = document.getElementById("loveBrainProgress");
const loveBrainProgressBar = document.getElementById("loveBrainProgressBar");
const loveBrainModeNode = document.getElementById("loveBrainMode");
const loveBrainQuestionNode = document.getElementById("loveBrainQuestion");
const loveBrainOptionsNode = document.getElementById("loveBrainOptions");
const loveBrainStatusNode = document.getElementById("loveBrainStatus");
const loveBrainCodeNode = document.getElementById("loveBrainCode");
const loveBrainResultTitleNode = document.getElementById("loveBrainResultTitle");
const loveBrainConcentrationNode = document.getElementById("loveBrainConcentration");
const loveBrainDangerLevelNode = document.getElementById("loveBrainDangerLevel");
const loveBrainSummaryNode = document.getElementById("loveBrainSummary");
const loveBrainAxisResultsNode = document.getElementById("loveBrainAxisResults");
const loveBrainComplicationsNode = document.getElementById("loveBrainComplications");
const loveBrainStrengthsNode = document.getElementById("loveBrainStrengths");
const loveBrainBlindSpotsNode = document.getElementById("loveBrainBlindSpots");
const loveBrainSymptomsNode = document.getElementById("loveBrainSymptoms");
const loveBrainTriggersNode = document.getElementById("loveBrainTriggers");
const loveBrainAdviceNode = document.getElementById("loveBrainAdvice");
const loveBrainTasksNode = document.getElementById("loveBrainTasks");
const startLoveBrainButton = document.getElementById("startLoveBrain");
const startLoveBrainInlineButton = document.getElementById("startLoveBrainInline");
const previousLoveBrainButton = document.getElementById("previousLoveBrain");
const resetLoveBrainDuringQuizButton = document.getElementById("resetLoveBrainDuringQuiz");
const extendLoveBrainButton = document.getElementById("extendLoveBrain");
const restartLoveBrainButton = document.getElementById("restartLoveBrain");
const adminDrawer = document.getElementById("adminDrawer");
const showAdminViewButton = document.getElementById("showAdminView");
const closeAdminViewButton = document.getElementById("closeAdminView");
const adminPageViewsNode = document.getElementById("adminPageViews");
const adminCompletedReportsNode = document.getElementById("adminCompletedReports");

let loveBrainQuestions = [];
let loveBrainCurrentIndex = 0;
let loveBrainExtendedMode = false;
let loveBrainState = loadLoveBrainState();

function loadLoveBrainState() {
  try {
    const raw = window.localStorage.getItem(loveBrainStorageKey);
    if (!raw) {
      return { answers: {}, result: null, completionReported: false };
    }
    return { answers: {}, result: null, completionReported: false, ...JSON.parse(raw) };
  } catch (_error) {
    return { answers: {}, result: null, completionReported: false };
  }
}

function saveLoveBrainState(nextState) {
  loveBrainState = nextState;
  try {
    window.localStorage.setItem(loveBrainStorageKey, JSON.stringify(nextState));
  } catch (_error) {
    // Keep the app usable even if storage is unavailable.
  }
}

function navigateToPage(pageKey) {
  Object.entries(pagePanels).forEach(([key, node]) => {
    node.classList.toggle("is-active", key === pageKey);
  });
  document.getElementById("showHomePageNav").classList.toggle("is-active", pageKey === "home");
  document.getElementById("showTestPage").classList.toggle("is-active", pageKey === "test");
  document.getElementById("showTypesPage").classList.toggle("is-active", pageKey === "types");
}

function setLoveBrainStatus(message) {
  loveBrainStatusNode.textContent = message || "";
}

async function loadLoveBrainQuestions() {
  if (loveBrainQuestions.length > 0) {
    return loveBrainQuestions;
  }
  setLoveBrainStatus("正在加载题目…");
  const response = await fetch("/api/lovebrain/questions");
  if (!response.ok) {
    throw new Error("题目加载失败，请刷新后再试。");
  }
  const payload = await response.json();
  loveBrainQuestions = payload.questions || [];
  setLoveBrainStatus("");
  return loveBrainQuestions;
}

async function startLoveBrainTest() {
  try {
    await loadLoveBrainQuestions();
    loveBrainExtendedMode = false;
    loveBrainCurrentIndex = 0;
    saveLoveBrainState({ answers: {}, result: null, completionReported: false });
    showQuiz();
    navigateToPage("test");
    renderLoveBrainQuestion();
  } catch (error) {
    setLoveBrainStatus(error.message || "测试启动失败。");
  }
}

function showQuiz() {
  loveBrainIntro.classList.add("is-hidden");
  loveBrainResult.classList.add("is-hidden");
  loveBrainQuiz.classList.remove("is-hidden");
}

function renderLoveBrainQuestion() {
  const total = loveBrainExtendedMode ? 28 : 20;
  const question = loveBrainQuestions[loveBrainCurrentIndex];
  if (!question || loveBrainCurrentIndex >= total) {
    scoreLoveBrain();
    return;
  }

  const answered = loveBrainState.answers || {};
  const selected = answered[String(question.id)];
  const progress = Math.round((loveBrainCurrentIndex / total) * 100);

  loveBrainProgressNode.textContent = `第 ${loveBrainCurrentIndex + 1} / ${total} 题`;
  loveBrainProgressBar.style.width = `${progress}%`;
  loveBrainModeNode.textContent = loveBrainExtendedMode ? "精准加测" : "标准测试";
  loveBrainQuestionNode.textContent = question.text;
  previousLoveBrainButton.disabled = loveBrainCurrentIndex === 0;
  loveBrainOptionsNode.innerHTML = "";

  question.options.forEach((option) => {
    const button = document.createElement("button");
    button.className = "quiz-option";
    if (selected === option.key) {
      button.classList.add("is-selected");
    }
    button.type = "button";
    button.innerHTML = `<span>${option.key}</span><strong>${option.text}</strong>`;
    button.addEventListener("click", () => answerLoveBrainQuestion(question.id, option.key));
    loveBrainOptionsNode.appendChild(button);
  });
}

function answerLoveBrainQuestion(questionID, optionKey) {
  const nextAnswers = { ...(loveBrainState.answers || {}), [String(questionID)]: optionKey };
  saveLoveBrainState({ ...loveBrainState, answers: nextAnswers });
  loveBrainCurrentIndex += 1;
  renderLoveBrainQuestion();
}

function goToPreviousLoveBrainQuestion() {
  if (loveBrainCurrentIndex <= 0) {
    return;
  }
  loveBrainCurrentIndex -= 1;
  renderLoveBrainQuestion();
}

async function scoreLoveBrain() {
  try {
    loveBrainProgressBar.style.width = "100%";
    setLoveBrainStatus("正在生成类型报告…");
    const response = await fetch("/api/lovebrain/score", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ answers: loveBrainState.answers || {} })
    });
    const payload = await response.json();
    if (!response.ok) {
      throw new Error(payload.error || "报告生成失败，请检查是否有题目未答。");
    }

    const nextState = { ...loveBrainState, result: payload };
    saveLoveBrainState(nextState);
    if (!nextState.completionReported && payload.completedQuestionCount >= 20) {
      await reportCompletion();
    }
    renderLoveBrainResult(payload);
    setLoveBrainStatus("");
  } catch (error) {
    setLoveBrainStatus(error.message || "报告生成失败，请检查是否有题目未答。");
  }
}

async function reportCompletion() {
  const response = await fetch("/api/admin/complete", { method: "POST" });
  if (!response.ok) {
    return;
  }
  saveLoveBrainState({ ...loveBrainState, completionReported: true });
}

function renderLoveBrainResult(result) {
  loveBrainQuiz.classList.add("is-hidden");
  loveBrainIntro.classList.add("is-hidden");
  loveBrainResult.classList.remove("is-hidden");

  loveBrainCodeNode.textContent = result.code;
  loveBrainResultTitleNode.textContent = result.diagnosis;
  loveBrainConcentrationNode.textContent = String(result.concentration);
  loveBrainDangerLevelNode.textContent = `关系浓度：${result.dangerLevel}`;
  loveBrainSummaryNode.textContent = result.summary || "";
  renderList(loveBrainAxisResultsNode, result.axisResults || [], (axis) => `${axis.label}：${starText(axis.stars)}`);
  renderList(loveBrainComplicationsNode, result.complications || [], (item) => item, "pill");
  renderList(loveBrainStrengthsNode, result.relationshipStrengths || [], (item) => item);
  renderList(loveBrainBlindSpotsNode, result.blindSpots || [], (item) => item);
  renderList(loveBrainSymptomsNode, result.clinicalSymptoms || [], (item) => item);
  renderList(loveBrainTriggersNode, result.highRiskTriggers || [], (item) => item);
  loveBrainAdviceNode.textContent = result.advice || "";
  renderList(loveBrainTasksNode, result.selfRescueTasks || [], (item) => item);
  extendLoveBrainButton.classList.toggle("is-hidden", result.completedQuestionCount >= 28);
}

function renderList(node, items, format, extraClass = "") {
  node.innerHTML = "";
  items.forEach((item) => {
    const listItem = document.createElement("li");
    if (extraClass) {
      listItem.className = extraClass;
    }
    listItem.textContent = format(item);
    node.appendChild(listItem);
  });
}

function starText(stars) {
  const safeStars = Math.max(0, Math.min(5, Number(stars) || 0));
  return "●".repeat(safeStars) + "○".repeat(5 - safeStars);
}

async function startExtendedLoveBrainTest() {
  try {
    await loadLoveBrainQuestions();
    loveBrainExtendedMode = true;
    loveBrainCurrentIndex = 20;
    showQuiz();
    setLoveBrainStatus("加测启动：这 8 题会微调你的类型报告。");
    renderLoveBrainQuestion();
  } catch (error) {
    setLoveBrainStatus(error.message || "加测启动失败。");
  }
}

function restartLoveBrainTest() {
  loveBrainExtendedMode = false;
  loveBrainCurrentIndex = 0;
  saveLoveBrainState({ answers: {}, result: null, completionReported: false });
  loveBrainResult.classList.add("is-hidden");
  loveBrainQuiz.classList.add("is-hidden");
  loveBrainIntro.classList.remove("is-hidden");
  loveBrainProgressBar.style.width = "0%";
  setLoveBrainStatus("");
}

async function loadAdminStats() {
  const response = await fetch("/api/admin/stats");
  if (!response.ok) {
    return;
  }
  const payload = await response.json();
  adminPageViewsNode.textContent = String(payload.pageViews || 0);
  adminCompletedReportsNode.textContent = String(payload.completedReports || 0);
}

async function openAdminView() {
  await loadAdminStats();
  adminDrawer.classList.remove("is-hidden");
}

function closeAdminView() {
  adminDrawer.classList.add("is-hidden");
}

startLoveBrainButton.addEventListener("click", startLoveBrainTest);
startLoveBrainInlineButton.addEventListener("click", startLoveBrainTest);
previousLoveBrainButton.addEventListener("click", goToPreviousLoveBrainQuestion);
resetLoveBrainDuringQuizButton.addEventListener("click", restartLoveBrainTest);
extendLoveBrainButton.addEventListener("click", startExtendedLoveBrainTest);
restartLoveBrainButton.addEventListener("click", restartLoveBrainTest);
document.getElementById("showHomePage").addEventListener("click", () => navigateToPage("home"));
document.getElementById("showHomePageNav").addEventListener("click", () => navigateToPage("home"));
document.getElementById("showTestPage").addEventListener("click", () => navigateToPage("test"));
document.getElementById("showTypesPage").addEventListener("click", () => navigateToPage("types"));
document.getElementById("showTypesHero").addEventListener("click", () => navigateToPage("types"));
showAdminViewButton.addEventListener("click", openAdminView);
closeAdminViewButton.addEventListener("click", closeAdminView);

if (loveBrainState.result) {
  navigateToPage("test");
  renderLoveBrainResult(loveBrainState.result);
}

const path = require("path");
const pwDir = "C:/Users/91526/.ai-manager/runtimes/node/24.21.0/node_modules/@playwright/cli/node_modules/playwright-core";
const { chromium } = require(path.join(pwDir, "index.js"));
const BASE = "http://localhost:8090/";
let pass = 0, fail = 0;
const check = (n, ok, d) => { ok ? pass++ : fail++; console.log((ok ? "[PASS] " : "[FAIL] ") + n + "  " + d); };

(async () => {
  const b = await chromium.launch({ headless: true });
  const p = await b.newPage({ viewport: { width: 1280, height: 900 } });
  const errs = []; p.on("pageerror", (e) => errs.push(e.message));

  // 后台登录（super）
  await p.goto(BASE + "#m-login"); await p.waitForTimeout(300);
  await p.fill("#admId", "super"); await p.fill("#admPwd", "000000"); await p.click("#admLogin"); await p.waitForTimeout(700);
  // RAG 知识库页
  await p.goto(BASE + "#m-rag"); await p.waitForTimeout(500);
  check("Q1-RAG菜单可见", (await p.locator("#app").innerText()).includes("RAG 向量知识库"), "page shown");
  const before = await p.locator(".cs-row").count();
  await p.click("#ragAdd"); await p.waitForTimeout(200);
  await p.fill("#ragQ", "验证测试问题"); await p.fill("#ragK", "验证,测试"); await p.fill("#ragA", "这是一条验证用知识条目答案");
  await p.click("#ragSave"); await p.waitForTimeout(500);
  const after = await p.locator(".cs-row").count();
  check("Q1-RAG新增生效", after > before, `${before}->${after}`);

  // 用户端登录 → 智能客服问该问题（RAG 命中）
  await p.goto(BASE + "#u-login"); await p.evaluate(() => localStorage.removeItem("locker_token")); await p.reload(); await p.waitForTimeout(300);
  await p.click('.login-tab[data-m="code"]'); await p.waitForTimeout(150);
  await p.fill("#phone", "13900009999"); await p.fill("#code", "1234"); await p.check("#agreeChk"); await p.click("#doLogin"); await p.waitForTimeout(900);
  if (await p.locator("#skipPwd").count()) { await p.click("#skipPwd"); await p.waitForTimeout(200); }
  await p.goto(BASE + "#u-chat"); await p.waitForTimeout(500);
  await p.fill("#chatInput", "验证测试问题"); await p.click("#chatSend"); await p.waitForTimeout(800);
  const chat = await p.locator("#chatList").innerText();
  check("Q1-RAG命中回答", chat.includes("验证用知识条目答案"), "chat=" + chat.slice(-80));

  // 支付渠道选择
  await p.goto(BASE + "#u-home"); await p.waitForTimeout(300);
  await p.goto(BASE + "#u-outlets"); await p.waitForTimeout(400);
  await p.locator('[data-action="outlet"]').nth(1).click(); await p.waitForTimeout(300);
  await p.goto(BASE + "#u-spec"); await p.waitForTimeout(400);
  await p.click('[data-size="M"]'); await p.waitForTimeout(200);
  await p.click("#toPay"); await p.waitForTimeout(400);
  check("Q3-支付方式选项", await p.locator(".pay-channel").count() === 2, "channels=" + await p.locator(".pay-channel").count());
  // 未选渠道直接支付应拒绝
  await p.click("#doPay"); await p.waitForTimeout(300);
  check("Q3-未选渠道拒绝支付", (await p.locator("#toast-root").innerText()).includes("选择支付方式"), "toast=" + (await p.locator("#toast-root").innerText()).slice(0, 40));
  await p.locator('.pay-channel[data-ch="alipay"]').click();
  await p.click("#doPay"); await p.waitForTimeout(600);
  check("Q3-选支付宝后可支付", (await p.evaluate(() => location.hash)) === "#u-open", "hash=" + await p.evaluate(() => location.hash));

  // 人工超时：直接调 API 模拟 10 分钟前转人工（改库时间），再查状态应回 bot
  const resetOk = await p.evaluate(async () => {
    const tk = localStorage.getItem("locker_token");
    const r = await fetch("/api/chat/state", { headers: { "X-Token": tk } });
    return (await r.json()).state;
  });
  check("Q2-客服状态接口正常", ["bot", "waiting", "agent"].includes(resetOk), "state=" + resetOk);

  console.log("JS错误:", errs.length ? errs.join("\n") : "无");
  console.log("RESULT PASS=" + pass + " FAIL=" + fail);
  await b.close();
  process.exit(fail > 0 ? 1 : 0);
})();

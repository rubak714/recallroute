// Walks through the whole app in a real browser: notes, cards, quiz, question,
// review, routes. Needs a running server. Set SHOTS to a folder for pictures.
const assert = require('node:assert');
const {chromium} = require('playwright');

const url = process.env.URL || 'http://127.0.0.1:8080';
const shots = process.env.SHOTS;
const dark = process.env.DARK === '1';
const slow = 5 * 60 * 1000; // a local model may take its time

const notes = {
  title: 'Photosynthesis',
  body: `Photosynthesis turns light energy into chemical energy. It happens in the chloroplasts of plant cells.
The light reactions take place in the thylakoid membrane. Chlorophyll absorbs light, water is split, and oxygen is released as a by-product.
The Calvin cycle takes place in the stroma. The enzyme that fixes CO2 is called RuBisCO.
The Calvin cycle stops soon after dark, because ATP and NADPH run out.
On hot, dry days plants close their stomata to save water. Then less CO2 enters the leaf.`,
};

let page;
(async () => {
  const browser = await chromium.launch();
  page = await browser.newPage({
    viewport: {width: 412, height: 860},
    deviceScaleFactor: 2,
    colorScheme: dark ? 'dark' : 'light',
  });
  const problems = [];
  page.on('pageerror', (e) => problems.push(e.message));
  page.on('response', (r) => r.status() >= 400 && problems.push(`${r.status()} ${r.url()}`));
  // The app has to work without any other server.
  page.on('request', (r) => {
    const target = new URL(r.url());
    if (target.protocol.startsWith('http') && target.origin !== new URL(url).origin) problems.push(`calls ${target.origin}`);
  });
  const shot = async (name) => {
    await page.waitForTimeout(500);
    if (shots) await page.screenshot({path: `${shots}/${name}${dark ? '-dark' : ''}.png`});
  };
  const button = (name) => page.getByRole('button', {name});
  const shows = (text, timeout = 15000) => page.getByText(text).first().waitFor({timeout});

  // Flutter moves its hidden text field when the focus changes, and text that
  // arrives in that moment is lost. So wait for the focus, and look at the result.
  const type = async (label, text) => {
    const field = page.getByLabel(label);
    for (let i = 0; i < 5; i++) {
      await field.click();
      await page.waitForTimeout(300);
      await field.fill(text);
      await page.waitForTimeout(300);
      if ((await field.inputValue()) === text) return;
    }
    throw new Error(`could not type into ${label}`);
  };

  await page.goto(url);
  // Flutter draws on a canvas. This switches on the text layer that screen readers use.
  await page.locator('flt-semantics-placeholder').evaluate((e) => e.click());
  await shows('What are you studying?');
  await shot('start');

  await button('Add notes').click();
  await type('Title', notes.title);
  await type('Your notes', notes.body);
  await button('Save notes').click();

  await button('Make cards').click();
  await button('Start quiz').waitFor({timeout: slow});
  await shot('cards');

  await type('Ask your notes', 'Why does the Calvin cycle stop soon after dark?');
  await button('Ask').click();
  await shows('From your notes', slow);
  await shot('answer');

  await button('Start quiz').click();
  await shows('Question 1 of');
  // The first button is Back, the second one is the first option.
  await page.locator('flt-semantics[role=button]').nth(1).click();
  await shows('From your notes');
  await shot('quiz');
  await button('Back').click();
  await button('Back').click();

  await page.getByRole('tab', {name: 'Review'}).click();
  await button('Show answer').click();
  await shows('How well did you know it?');
  await shot('review');
  const left = Number((await page.getByText(/cards? left/).first().textContent()).match(/\d+/)[0]);
  await button(/Good/).click();
  await shows(left === 1 ? 'Nothing is due.' : `${left - 1} card`);

  await page.getByRole('tab', {name: 'Routes'}).click();
  await shows('Last requests');
  await shot('routes');

  assert.deepEqual(problems, []);
  console.log('The whole walk worked.');
  await browser.close();
})().catch(async (e) => {
  console.error(e);
  await page?.screenshot({path: 'failed.png'});
  process.exit(1);
});

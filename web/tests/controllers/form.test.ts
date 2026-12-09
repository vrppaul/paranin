// The form in the Dialog asked one question at a time, run over the résumé's first screen the server draws
// (tests/drawn.ts), its letter posted to a stub in place of the host, which answers as the host would.
import { readFileSync } from "node:fs";
import { join } from "node:path";
import { expect, test, vi } from "vitest";
import type { LetterAnswer } from "../../src/domain/clientdata";
import { startForm, type Post } from "../../src/controllers/form";
import { drawnPage } from "../drawn";

const resumePage = drawnPage("/");

// The parts as the server draws them: the form, each question by its field and the line it leaves, its Next and its
// Skip, the words of a problem and of a letter not sent, and what a letter sent shows
const DIALOG = '[data-part="write"]';
const FORM = '[data-part="write-form"]';
const QUESTION = '[data-part="question"]';
const LINE = '[data-part="answered"]';
const NEXT = '[data-part="next"]';
const SKIP = '[data-part="skip"]';
const PROBLEM = '[data-part="problem"]';
const NOT_SENT = '[data-part="not-sent"]';
const SENT = '[data-part="sent"]';
const SENT_MAIL = '[data-part="sent-mail"]';
// The subject the salary is asked of, as the form marks it, and another
const SALARY_SUBJECT = `${FORM} [name="about"][data-asks-salary]`;
const OTHER_SUBJECT = `${FORM} [name="about"]:not([data-asks-salary])`;

// The fields of the letter as the host names them, and what the test writes in them
const MAIL = "mail";
const NAME = "name";
const ABOUT = "about";
const SALARY = "salary";
const CURRENCY = "currency";
const MESSAGE = "message";
const WRITTEN_MAIL = "jane@example.com";
const WRITTEN_MESSAGE = "Hello";

// The key code a browser gives a key an input method holds (UI Events, keyCode)
const IME_KEY = 229;

// The host's statuses: a letter sent, refused, and not taken as too many came at once
const SENT_STATUS = 200;
const REFUSED_STATUS = 422;
const TOO_MANY_STATUS = 429;

// A status a host answers with where something went wrong it does not say
const FAILED_STATUS = 500;

// The field the host reads how long the form's page was open from, as it names it; how long a test's page has been
// open, as performance.now says it, and as the field says it, in whole milliseconds
const FORM_OPEN_FIELD = "open_ms";
const PAGE_OPEN = 12345.4;
const SAID_OPEN = "12345";

/** A stub of the host, posted to as fetch is. */
type StubbedPost = ReturnType<typeof vi.fn<Post>>;

/** The résumé's first screen, its form started, posting to a stub that answers with a status and an answer. */
function started(status: number, answer: LetterAnswer): StubbedPost {
  return startedWith(answering(status, answer));
}

/** The résumé's first screen, its form started, posting to a stub, the page open as long as the test's clock says. */
function startedWith(post: StubbedPost): StubbedPost {
  const parsed = new DOMParser().parseFromString(resumePage, "text/html");
  document.documentElement.innerHTML = parsed.documentElement.innerHTML;
  found(DIALOG).toggleAttribute("open", true);
  startForm(document, post, () => PAGE_OPEN);
  return post;
}

/** A stub of the host that never answers, as where the network fails. */
function unreached(): StubbedPost {
  return vi.fn<Post>(() => Promise.reject(new TypeError("the network failed")));
}

/** A stub of the host answering with a status and an answer. */
function answering(status: number, answer: LetterAnswer): StubbedPost {
  return vi.fn<Post>(() => Promise.resolve(new Response(JSON.stringify(answer), { status })));
}

/** The element of the page a selector finds, which the page draws. */
function found(selector: string): HTMLElement {
  const element = document.querySelector<HTMLElement>(selector);
  if (element === null) {
    throw new Error(`the page has no ${selector}`);
  }
  return element;
}

/** The input of a field of the form, its first where it has several. */
function inputOf(field: string): HTMLInputElement | HTMLTextAreaElement {
  return found(`${FORM} [name="${field}"]`) as HTMLInputElement | HTMLTextAreaElement;
}

/** The field of the question the form asks now, the one in sight. */
function asked(): string | undefined {
  return document.querySelector<HTMLElement>(`${QUESTION}:not([hidden])`)?.dataset["field"];
}

/** The fields whose lines stand where they were asked. */
function lines(): (string | undefined)[] {
  return [...document.querySelectorAll<HTMLElement>(`${LINE}:not([hidden])`)].map((line) => line.dataset["field"]);
}

/** Types into a field as a reader does. */
function type(field: string, written: string): void {
  const input = inputOf(field);
  input.value = written;
  input.dispatchEvent(new Event("input", { bubbles: true }));
}

/** Presses a key in a field. */
function press(field: string, init: KeyboardEventInit): void {
  inputOf(field).dispatchEvent(new KeyboardEvent("keydown", { bubbles: true, cancelable: true, ...init }));
}

/** Answers the mail and skips the optional questions, up to the message. */
function answerToMessage(): void {
  type(MAIL, WRITTEN_MAIL);
  found(NEXT).click();
  found(SKIP).click();
  found(SKIP).click();
}

/** Holds while the letter posted waits on its answer, Next busy, and passes once the answer has come. */
function answered(): void {
  expect(found(NEXT).getAttribute("aria-busy")).toBeNull();
}

/** The fields a letter posted held, as the stub was handed them. */
function postedFields(post: ReturnType<typeof vi.fn<Post>>): URLSearchParams | undefined {
  const body = post.mock.calls[0]?.[1].body;
  return body instanceof URLSearchParams ? body : undefined;
}

test("the form asks its first question alone", () => {
  started(SENT_STATUS, {});
  expect({ asked: asked(), lines: lines() }).toEqual({ asked: MAIL, lines: [] });
});

test("Next on a question answered asks the next, the keys on it, the answered one standing as its line", () => {
  started(SENT_STATUS, {});
  type(MAIL, WRITTEN_MAIL);
  found(NEXT).click();
  expect({ asked: asked(), focused: document.activeElement === inputOf(NAME), lines: lines() }).toEqual({
    asked: NAME,
    focused: true,
    lines: [MAIL],
  });
});

test("a second press on Send while the letter goes posts it once", () => {
  const post = started(SENT_STATUS, {});
  answerToMessage();
  type(MESSAGE, WRITTEN_MESSAGE);
  found(NEXT).click();
  found(NEXT).click();
  expect(post).toHaveBeenCalledTimes(1);
});

test("Next on a required question unanswered says it is missing and asks it still", () => {
  started(SENT_STATUS, {});
  found(NEXT).click();
  const missing = found(`${PROBLEM}[data-field="${MAIL}"][data-problem="missing"]`);
  expect({ asked: asked(), said: !missing.hidden }).toEqual({ asked: MAIL, said: true });
});

test("Skip stands on an optional question alone", () => {
  started(SENT_STATUS, {});
  const onMail = !found(SKIP).hidden;
  type(MAIL, WRITTEN_MAIL);
  found(NEXT).click();
  expect({ onMail, onName: !found(SKIP).hidden }).toEqual({ onMail: false, onName: true });
});

test("Skip passes an optional question and forgets its answer", () => {
  started(SENT_STATUS, {});
  type(MAIL, WRITTEN_MAIL);
  found(NEXT).click();
  type(NAME, "Jane");
  found(SKIP).click();
  expect({ asked: asked(), name: inputOf(NAME).value }).toEqual({ asked: ABOUT, name: "" });
});

test("Enter on a line does what Next does", () => {
  started(SENT_STATUS, {});
  type(MAIL, WRITTEN_MAIL);
  press(MAIL, { key: "Enter" });
  expect(asked()).toBe(NAME);
});

test("Enter on an optional question unanswered skips it, where a press on Next waits on it", () => {
  started(SENT_STATUS, {});
  type(MAIL, WRITTEN_MAIL);
  found(NEXT).click();
  found(NEXT).click();
  const afterNext = asked();
  press(NAME, { key: "Enter" });
  expect({ afterNext, afterEnter: asked() }).toEqual({ afterNext: NAME, afterEnter: ABOUT });
});

test("Next on a mail that is none says so and asks it still, the words going as the reader types", () => {
  started(SENT_STATUS, {});
  type(MAIL, "jane");
  found(NEXT).click();
  const malformed = found(`${PROBLEM}[data-field="${MAIL}"][data-problem="malformed"]`);
  const said = { asked: asked(), said: !malformed.hidden };
  type(MAIL, "jane@");
  expect({ said, afterTyping: !malformed.hidden }).toEqual({ said: { asked: MAIL, said: true }, afterTyping: false });
});

/** An address of the letter's fixture, and whether the page's pattern lets it through: a Unicode space does pass it,
 * which the server refuses at send. */
interface MailCase {
  address: string;
  patternMatches: boolean;
}

const MAIL_CASES = JSON.parse(
  readFileSync(join(import.meta.dirname, "../../../internal/letter/testdata/mails.json"), "utf8"),
) as MailCase[];

test.each(MAIL_CASES)("the mail's pattern takes $address: $patternMatches", ({ address, patternMatches }) => {
  started(SENT_STATUS, {});
  type(MAIL, address);
  expect(!(inputOf(MAIL) as HTMLInputElement).validity.patternMismatch).toBe(patternMatches);
});

// The address offered for a mistyped mail, and the button that takes it
const TYPO = '[data-part="typo"]';
const TYPO_TAKE = '[data-part="typo-take"]';
const TYPO_MAIL = "jane@gmial.com";
const TYPO_OFFER = "jane@gmail.com";

test("Next on a mail that looks mistyped offers the address, asks it still and, Next again, passes it as typed", () => {
  started(SENT_STATUS, {});
  type(MAIL, TYPO_MAIL);
  found(NEXT).click();
  const offered = { asked: asked(), hidden: found(TYPO).hidden, offer: found(TYPO_TAKE).textContent };
  found(NEXT).click();
  expect({ offered, afterNext: asked(), mail: inputOf(MAIL).value }).toEqual({
    offered: { asked: MAIL, hidden: false, offer: TYPO_OFFER },
    afterNext: NAME,
    mail: TYPO_MAIL,
  });
});

test("the mail is described by the address offered while it shows, as by the words of a problem", () => {
  started(SENT_STATUS, {});
  type(MAIL, TYPO_MAIL);
  found(NEXT).click();
  const describedBy = (): string[] => (inputOf(MAIL).getAttribute("aria-describedby") ?? "").split(" ");
  const offering = describedBy().includes(found(TYPO).id);
  type(MAIL, "jane@gmial.co");
  expect({ offering, afterTyping: describedBy().includes(found(TYPO).id) }).toEqual({
    offering: true,
    afterTyping: false,
  });
});

test("a press on the address offered puts it in the mail and the offer goes; typing takes the offer away too", () => {
  started(SENT_STATUS, {});
  type(MAIL, TYPO_MAIL);
  found(NEXT).click();
  // the answer tells its change as it loses the focus to the button, which must stay to be pressed
  inputOf(MAIL).dispatchEvent(new Event("change", { bubbles: true }));
  const shownAfterChange = !found(TYPO).hidden;
  found(TYPO_TAKE).click();
  const taken = {
    mail: inputOf(MAIL).value,
    hidden: found(TYPO).hidden,
    focused: document.activeElement === inputOf(MAIL),
  };
  type(MAIL, TYPO_MAIL);
  found(NEXT).click();
  type(MAIL, "jane@gmial.co");
  expect({ shownAfterChange, taken, hiddenAfterTyping: found(TYPO).hidden }).toEqual({
    shownAfterChange: true,
    taken: { mail: TYPO_OFFER, hidden: true, focused: true },
    hiddenAfterTyping: true,
  });
});

test("Enter on the button that takes the address offered presses it and does not pass the question", () => {
  started(SENT_STATUS, {});
  type(MAIL, TYPO_MAIL);
  found(NEXT).click();
  found(TYPO_TAKE).dispatchEvent(new KeyboardEvent("keydown", { key: "Enter", bubbles: true, cancelable: true }));
  expect(asked()).toBe(MAIL);
});

/** Asks the salary: the mail answered, the name skipped, and the subject the salary is asked of chosen. */
function askSalary(): void {
  type(MAIL, WRITTEN_MAIL);
  found(NEXT).click();
  found(SKIP).click();
  found(SALARY_SUBJECT).click();
  found(NEXT).click();
}

test("Next on a salary's bracket with no currency says to choose one and asks it still", () => {
  started(SENT_STATUS, {});
  askSalary();
  found(`${FORM} [name="${SALARY}"]`).click();
  found(NEXT).click();
  const missing = found(`${PROBLEM}[data-field="${CURRENCY}"][data-problem="missing"]`);
  const said = { asked: asked(), said: !missing.hidden };
  found(`${FORM} [name="${CURRENCY}"]`).click();
  expect({ said, afterChoosing: !missing.hidden }).toEqual({
    said: { asked: SALARY, said: true },
    afterChoosing: false,
  });
});

test("a salary refused for its currency gives the keys to the currency's first radio", () => {
  started(SENT_STATUS, {});
  askSalary();
  found(`${FORM} [name="${SALARY}"]`).click();
  found(NEXT).click();
  expect(document.activeElement).toBe(found(`${FORM} [name="${CURRENCY}"]`));
});

test("a currency chosen with no bracket is no answer: Enter skips the salary and forgets the currency", () => {
  started(SENT_STATUS, {});
  askSalary();
  found(`${FORM} [name="${CURRENCY}"]`).click();
  press(CURRENCY, { key: "Enter" });
  expect({ asked: asked(), currency: document.querySelector(`${FORM} [name="${CURRENCY}"]:checked`) }).toEqual({
    asked: MESSAGE,
    currency: null,
  });
});

test.each([
  { name: "as the browser says", init: { key: "Enter", isComposing: true } },
  { name: "as WebKit says, by the key code of a key an input method holds", init: { key: "Enter", keyCode: IME_KEY } },
])("the Enter that ends a word an input method composes stays the method's, $name", ({ init }) => {
  started(SENT_STATUS, {});
  type(MAIL, WRITTEN_MAIL);
  press(MAIL, init);
  expect(asked()).toBe(MAIL);
});

test("a press on a question's line asks it again, and Next goes back to where the reader had got to", () => {
  started(SENT_STATUS, {});
  answerToMessage();
  found(`${LINE}[data-field="${MAIL}"]`).click();
  const askedAgain = { asked: asked(), lines: lines() };
  found(NEXT).click();
  expect({ askedAgain, back: { asked: asked(), lines: lines() } }).toEqual({
    askedAgain: { asked: MAIL, lines: [NAME, ABOUT] },
    back: { asked: MESSAGE, lines: [MAIL, NAME, ABOUT] },
  });
});

test("the salary, asked since the reader passed its place, is asked before they go back", () => {
  started(SENT_STATUS, {});
  type(MAIL, WRITTEN_MAIL);
  found(NEXT).click();
  found(SKIP).click();
  found(OTHER_SUBJECT).click();
  found(NEXT).click();
  found(`${LINE}[data-field="${ABOUT}"]`).click();
  found(SALARY_SUBJECT).click();
  found(NEXT).click();
  expect({ asked: asked(), lines: lines() }).toEqual({ asked: SALARY, lines: [MAIL, NAME, ABOUT] });
});

test("Enter in the message starts a new line, Ctrl+Enter sends the letter", () => {
  const post = started(SENT_STATUS, {});
  answerToMessage();
  type(MESSAGE, WRITTEN_MESSAGE);
  press(MESSAGE, { key: "Enter" });
  const postedOnEnter = post.mock.calls.length;
  press(MESSAGE, { key: "Enter", ctrlKey: true });
  const posted = postedFields(post);
  expect({ postedOnEnter, mail: posted?.get(MAIL), message: posted?.get(MESSAGE) }).toEqual({
    postedOnEnter: 0,
    mail: WRITTEN_MAIL,
    message: WRITTEN_MESSAGE,
  });
});

test("a letter goes saying how long its page has been open", () => {
  const post = started(SENT_STATUS, {});
  answerToMessage();
  type(MESSAGE, WRITTEN_MESSAGE);
  found(NEXT).click();
  expect(postedFields(post)?.get(FORM_OPEN_FIELD)).toBe(SAID_OPEN);
});

test("a letter sent shows every question asked as its line, and where the answer goes with the focus on it", async () => {
  started(SENT_STATUS, {});
  answerToMessage();
  type(MESSAGE, WRITTEN_MESSAGE);
  found(NEXT).click();
  await vi.waitFor(answered);
  // the message the reader leaves tells its change as it loses the focus, after the letter is sent
  inputOf(MESSAGE).dispatchEvent(new Event("change", { bubbles: true }));
  expect({
    said: !found(SENT).hidden,
    focused: document.activeElement === found(SENT),
    asked: asked(),
    lines: lines(),
    mail: found(SENT_MAIL).textContent,
  }).toEqual({
    said: true,
    focused: true,
    asked: undefined,
    lines: [MAIL, NAME, ABOUT, MESSAGE],
    mail: WRITTEN_MAIL,
  });
});

test("a letter refused shows each problem's words and asks the first question refused again", async () => {
  started(REFUSED_STATUS, { problems: [{ field: MAIL, kind: "malformed" }] });
  answerToMessage();
  type(MESSAGE, WRITTEN_MESSAGE);
  found(NEXT).click();
  await vi.waitFor(answered);
  const words = found(`${PROBLEM}[data-field="${MAIL}"][data-problem="malformed"]`);
  expect({ said: !words.hidden, asked: asked(), focused: document.activeElement === inputOf(MAIL) }).toEqual({
    said: true,
    asked: MAIL,
    focused: true,
  });
});

test.each([
  { name: "too many letters", post: () => answering(TOO_MANY_STATUS, { reason: "too-many" }), want: "too-many" },
  { name: "an answer that says not why", post: () => answering(FAILED_STATUS, {}), want: "not-kept" },
  { name: "no answer at all", post: unreached, want: "not-kept" },
])("a letter not sent for $name shows the words for why", async ({ post, want }) => {
  startedWith(post());
  answerToMessage();
  type(MESSAGE, WRITTEN_MESSAGE);
  found(NEXT).click();
  await vi.waitFor(answered);
  expect(shownReasons()).toEqual([want]);
});

/** The reasons whose words of a letter not sent stand in sight. */
function shownReasons(): (string | undefined)[] {
  return [...document.querySelectorAll<HTMLElement>(`${NOT_SENT}:not([hidden])`)].map((said) => said.dataset["reason"]);
}

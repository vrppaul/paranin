// The form's questions asked one at a time: which stand as lines, what the buttons show, what Next and Skip do and
// which keys do what Next does, over the form's five questions as the server asks them.
import { expect, test } from "vitest";
import {
  buttonsOf,
  linesOf,
  nextOf,
  pressesNext,
  skipOf,
  type CheckedAnswers,
  type Asking,
  type Move,
  type Question,
} from "../../src/domain/form";

/** A question of the test's form, named so a failure says which. */
interface Named extends Question {
  name: string;
}

// The form's questions, in order: the mail and the message required, the rest optional
const MAIL: Named = { name: "mail", kind: "line", required: true };
const NAME: Named = { name: "name", kind: "line", required: false };
const ABOUT: Named = { name: "about", kind: "choice", required: false };
const SALARY: Named = { name: "salary", kind: "salary", required: false };
const MESSAGE: Named = { name: "message", kind: "message", required: true };
const QUESTIONS = [MAIL, NAME, ABOUT, SALARY, MESSAGE];

/** Where the asking stands: the question asked, and those passed. */
function asking(asked: Named, passed: Named[] = []): Asking<Named> {
  return { asked, passed: new Set(passed) };
}

/** The answers given, as Next reads them: the questions answered, whether the salary is asked, the questions answered
 * wrongly and those answered as if mistyped. */
function answers(
  answered: Named[],
  salaryAsked = false,
  faulty: Named[] = [],
  mistyped: Named[] = [],
): CheckedAnswers<Named> {
  return { answered: new Set(answered), faulty: new Set(faulty), mistyped: new Set(mistyped), salaryAsked };
}

/** A move that asks a question, with those passed. */
function asks(asked: Named, passed: Named[]): Move<Named> {
  return { kind: "ask", asking: asking(asked, passed) };
}

test.each([
  {
    name: "a required question answered asks the next",
    asking: asking(MAIL),
    answers: answers([MAIL]),
    want: asks(NAME, [MAIL]),
  },
  {
    name: "a required question unanswered is refused",
    asking: asking(MAIL),
    answers: answers([]),
    want: { kind: "refuse" },
  },
  { name: "an optional question unanswered waits", asking: asking(NAME), answers: answers([]), want: { kind: "stay" } },
  {
    name: "an answer that looks mistyped is offered a correction",
    asking: asking(MAIL),
    answers: answers([MAIL], false, [], [MAIL]),
    want: { kind: "suggest" },
  },
  {
    name: "a question answered wrongly is refused",
    asking: asking(MAIL),
    answers: answers([MAIL], false, [MAIL]),
    want: { kind: "refuse" },
  },
  {
    name: "the subject the salary is asked of asks the salary",
    asking: asking(ABOUT, [MAIL, NAME]),
    answers: answers([ABOUT], true),
    want: asks(SALARY, [MAIL, NAME, ABOUT]),
  },
  {
    name: "any other subject passes the salary by",
    asking: asking(ABOUT, [MAIL, NAME]),
    answers: answers([ABOUT]),
    want: asks(MESSAGE, [MAIL, NAME, ABOUT]),
  },
  {
    name: "the last question answered sends",
    asking: asking(MESSAGE, [MAIL, NAME, ABOUT]),
    answers: answers([MESSAGE]),
    want: { kind: "send" },
  },
  {
    name: "a question asked again goes back to where the reader had got to",
    asking: asking(NAME, [MAIL, NAME, ABOUT]),
    answers: answers([NAME]),
    want: asks(MESSAGE, [MAIL, NAME, ABOUT]),
  },
  {
    name: "the salary asked since the reader passed its place is asked before they go back",
    asking: asking(ABOUT, [MAIL, NAME, ABOUT]),
    answers: answers([ABOUT], true),
    want: asks(SALARY, [MAIL, NAME, ABOUT]),
  },
  {
    name: "a question refused once the letter went is passed back to the last",
    asking: asking(MAIL, [MAIL, NAME, ABOUT]),
    answers: answers([MAIL]),
    want: asks(MESSAGE, [MAIL, NAME, ABOUT]),
  },
])("Next: $name", ({ asking, answers, want }) => {
  expect(nextOf(QUESTIONS, asking, answers)).toEqual(want);
});

test.each([
  {
    name: "an optional question is passed",
    asking: asking(NAME, [MAIL]),
    answers: answers([]),
    want: asks(ABOUT, [MAIL, NAME]),
  },
  { name: "a required question stays", asking: asking(MAIL), answers: answers([]), want: { kind: "stay" } },
  {
    name: "a question asked again goes back to where the reader had got to",
    asking: asking(ABOUT, [MAIL, NAME, ABOUT]),
    answers: answers([]),
    want: asks(MESSAGE, [MAIL, NAME, ABOUT]),
  },
])("Skip: $name", ({ asking, answers, want }) => {
  expect(skipOf(QUESTIONS, asking, answers)).toEqual(want);
});

test.each([
  {
    name: "a required question has no Skip and a Next that checks it",
    asking: asking(MAIL),
    answers: answers([]),
    want: { skips: false, waits: false, sends: false },
  },
  {
    name: "an optional question unanswered has Skip and a Next that waits",
    asking: asking(NAME, [MAIL]),
    answers: answers([]),
    want: { skips: true, waits: true, sends: false },
  },
  {
    name: "an optional question answered has a Next that goes on",
    asking: asking(NAME, [MAIL]),
    answers: answers([NAME]),
    want: { skips: true, waits: false, sends: false },
  },
  {
    name: "the last question's Next sends",
    asking: asking(MESSAGE, [MAIL, NAME, ABOUT]),
    answers: answers([]),
    want: { skips: false, waits: false, sends: true },
  },
  {
    name: "a question asked again has a Next that goes back, not one that sends",
    asking: asking(MAIL, [MAIL, NAME, ABOUT]),
    answers: answers([MAIL]),
    want: { skips: false, waits: false, sends: false },
  },
])("the buttons: $name", ({ asking, answers, want }) => {
  expect(buttonsOf(QUESTIONS, asking, answers)).toEqual(want);
});

test.each([
  {
    name: "every question passed, the salary not asked left out",
    asking: asking(MESSAGE, [MAIL, NAME, ABOUT, SALARY]),
    salaryAsked: false,
    want: [MAIL, NAME, ABOUT],
  },
  {
    name: "the salary too where it is asked",
    asking: asking(MESSAGE, [MAIL, NAME, ABOUT, SALARY]),
    salaryAsked: true,
    want: [MAIL, NAME, ABOUT, SALARY],
  },
  {
    name: "every one passed but the one asked again, none past where the reader had got to",
    asking: asking(NAME, [MAIL, NAME, ABOUT]),
    salaryAsked: false,
    want: [MAIL, ABOUT],
  },
  { name: "none before the first", asking: asking(MAIL), salaryAsked: false, want: [] },
])("the lines: $name", ({ asking, salaryAsked, want }) => {
  expect(linesOf(QUESTIONS, asking, answers([], salaryAsked))).toEqual(want);
});

test.each([
  { name: "Enter on a line", kind: "line", press: { enter: true, control: false }, want: true },
  { name: "Enter on a choice", kind: "choice", press: { enter: true, control: false }, want: true },
  { name: "Enter on the salary", kind: "salary", press: { enter: true, control: false }, want: true },
  {
    name: "not Enter in the message, a new line there",
    kind: "message",
    press: { enter: true, control: false },
    want: false,
  },
  { name: "Ctrl+Enter in the message", kind: "message", press: { enter: true, control: true }, want: true },
  { name: "not another key", kind: "line", press: { enter: false, control: true }, want: false },
] as const)("the keys: $name", ({ kind, press, want }) => {
  expect(pressesNext(kind, press)).toBe(want);
});

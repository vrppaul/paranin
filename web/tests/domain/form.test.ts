// The form's questions asked one at a time: which stand as lines, what the buttons show, what Next and Skip do and
// which keys do what Next does, over the form's five questions as the server asks them.
import { expect, test } from "vitest";
import {
  buttonsOf,
  nextOf,
  passedOf,
  pressesNext,
  skipOf,
  type Answers,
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

/** Where the asking stands: the question asked, and the furthest one reached, the asked one where none is named. */
function asking(asked: Named, furthest: Named = asked): Asking<Named> {
  return { asked, furthest };
}

/** The answers given: the questions answered, and whether the salary is asked. */
function answers(answered: Named[], salaryAsked = false): Answers<Named> {
  return { answered: new Set(answered), salaryAsked };
}

/** A move that asks a question, with the furthest one reached. */
function asks(asked: Named, furthest: Named = asked): Move<Named> {
  return { kind: "ask", asking: asking(asked, furthest) };
}

test.each([
  {
    name: "a required question answered asks the next",
    asking: asking(MAIL),
    answers: answers([MAIL]),
    want: asks(NAME),
  },
  {
    name: "a required question unanswered is refused",
    asking: asking(MAIL),
    answers: answers([]),
    want: { kind: "refuse" },
  },
  { name: "an optional question unanswered waits", asking: asking(NAME), answers: answers([]), want: { kind: "stay" } },
  {
    name: "the subject the salary is asked of asks the salary",
    asking: asking(ABOUT),
    answers: answers([ABOUT], true),
    want: asks(SALARY),
  },
  {
    name: "any other subject passes the salary by",
    asking: asking(ABOUT),
    answers: answers([ABOUT]),
    want: asks(MESSAGE),
  },
  {
    name: "the last question answered sends",
    asking: asking(MESSAGE),
    answers: answers([MESSAGE]),
    want: { kind: "send" },
  },
  {
    name: "a question asked again goes back to where the reader had got to",
    asking: asking(NAME, MESSAGE),
    answers: answers([NAME]),
    want: asks(MESSAGE),
  },
  {
    name: "where the reader had got to the salary, asked no more, it goes on to the next asked",
    asking: asking(NAME, SALARY),
    answers: answers([NAME]),
    want: asks(MESSAGE),
  },
])("Next: $name", ({ asking, answers, want }) => {
  expect(nextOf(QUESTIONS, asking, answers)).toEqual(want);
});

test.each([
  { name: "an optional question is passed", asking: asking(NAME), answers: answers([]), want: asks(ABOUT) },
  { name: "a required question stays", asking: asking(MAIL), answers: answers([]), want: { kind: "stay" } },
  {
    name: "a question asked again goes back to where the reader had got to",
    asking: asking(ABOUT, MESSAGE),
    answers: answers([]),
    want: asks(MESSAGE),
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
    asking: asking(NAME),
    answers: answers([]),
    want: { skips: true, waits: true, sends: false },
  },
  {
    name: "an optional question answered has a Next that goes on",
    asking: asking(NAME),
    answers: answers([NAME]),
    want: { skips: true, waits: false, sends: false },
  },
  {
    name: "the last question's Next sends",
    asking: asking(MESSAGE),
    answers: answers([]),
    want: { skips: false, waits: false, sends: true },
  },
])("the buttons: $name", ({ asking, answers, want }) => {
  expect(buttonsOf(QUESTIONS, asking, answers)).toEqual(want);
});

test.each([
  {
    name: "every question up to the one asked, the salary passed by",
    asking: asking(MESSAGE),
    salaryAsked: false,
    want: [MAIL, NAME, ABOUT],
  },
  {
    name: "the salary too where it is asked",
    asking: asking(MESSAGE),
    salaryAsked: true,
    want: [MAIL, NAME, ABOUT, SALARY],
  },
  {
    name: "every one up to the furthest but the one asked again",
    asking: asking(NAME, MESSAGE),
    salaryAsked: false,
    want: [MAIL, ABOUT, MESSAGE],
  },
  { name: "none before the first", asking: asking(MAIL), salaryAsked: false, want: [] },
])("the lines passed: $name", ({ asking, salaryAsked, want }) => {
  expect(passedOf(QUESTIONS, asking, answers([], salaryAsked))).toEqual(want);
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

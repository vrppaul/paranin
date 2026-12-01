// The form's questions asked one at a time (DESIGN.md, Form), with no page to touch: which question is asked, which
// stand as the lines of what was answered or skipped, what Next and Skip do on each, and which keys do what Next does.
// A question is whatever the caller holds of it, so a move names the question itself, never its place.

import { QuestionKindMessage, QuestionKindSalary, type QuestionKind } from "./clientdata";

/** A question of the form: how it is answered, and whether a letter must answer it. */
export interface Question {
  kind: QuestionKind;
  required: boolean;
}

/** Where the asking stands: the question asked, and those the reader has passed, answered or skipped, each of which
 * stands as its line. Where the reader has got to is the first question asked that they have not passed. */
export interface Asking<Asked extends Question> {
  asked: Asked;
  passed: ReadonlySet<Asked>;
}

/** What the reader has answered so far: the questions that hold an answer, and whether the salary is asked, as it is of
 * one subject alone. */
export interface Answers<Asked extends Question> {
  answered: ReadonlySet<Asked>;
  salaryAsked: boolean;
}

/** The answers as a press on Next reads them, which only Next looks for: besides each answer, those the page can tell
 * are wrong, and those that look mistyped and not yet offered a correction for. */
export interface CheckedAnswers<Asked extends Question> extends Answers<Asked> {
  faulty: ReadonlySet<Asked>;
  mistyped: ReadonlySet<Asked>;
}

/** The buttons at the form's foot: whether Skip stands, as on an optional question alone; whether Next waits, as on an
 * optional question unanswered, so the two never do one thing; and whether Next sends, as from the last question. */
export interface Buttons {
  skips: boolean;
  waits: boolean;
  sends: boolean;
}

/** What a press on Next or Skip does: nothing; says that a question is unanswered or wrong; offers a correction of an
 * answer that looks mistyped; sends the letter; or asks another question. */
export type Move<Asked extends Question> =
  | { kind: "stay" }
  | { kind: "refuse" }
  | { kind: "suggest" }
  | { kind: "send" }
  | { kind: "ask"; asking: Asking<Asked> };

/** A key pressed in a question: whether it is Enter, and whether Ctrl or ⌘ is held with it. */
export interface Press {
  enter: boolean;
  control: boolean;
}

/** The asking as the form opens: its first question asked, none passed. */
export function firstAsking<Asked extends Question>(first: Asked): Asking<Asked> {
  return { asked: first, passed: new Set() };
}

/** Whether a question is asked at all: the salary only while its subject is chosen. */
export function isAsked<Asked extends Question>(question: Asked, answers: Answers<Asked>): boolean {
  return question.kind !== QuestionKindSalary || answers.salaryAsked;
}

/** The questions that stand as their lines: each asked that the reader has passed, but the one asked again now. */
export function linesOf<Asked extends Question>(
  questions: readonly Asked[],
  asking: Asking<Asked>,
  answers: Answers<Asked>,
): Asked[] {
  return questions.filter(
    (question) => asking.passed.has(question) && question !== asking.asked && isAsked(question, answers),
  );
}

/** What the buttons show while a question is asked. */
export function buttonsOf<Asked extends Question>(
  questions: readonly Asked[],
  asking: Asking<Asked>,
  answers: Answers<Asked>,
): Buttons {
  const { asked } = asking;
  return {
    skips: !asked.required,
    waits: !asked.required && !answers.answered.has(asked),
    sends: onwardOf(questions, asking, answers) === undefined,
  };
}

/** What Next does: waits on an optional question unanswered, refuses a required one, refuses an answer the page can
 * tell is wrong, offers a correction of one that looks mistyped, and passes one answered. */
export function nextOf<Asked extends Question>(
  questions: readonly Asked[],
  asking: Asking<Asked>,
  answers: CheckedAnswers<Asked>,
): Move<Asked> {
  if (!answers.answered.has(asking.asked)) {
    return asking.asked.required ? { kind: "refuse" } : { kind: "stay" };
  }
  if (answers.faulty.has(asking.asked)) {
    return { kind: "refuse" };
  }
  return answers.mistyped.has(asking.asked) ? { kind: "suggest" } : passed(questions, asking, answers);
}

/** What Skip does: nothing on a required question; on an optional one, what Next would with it answered. */
export function skipOf<Asked extends Question>(
  questions: readonly Asked[],
  asking: Asking<Asked>,
  answers: Answers<Asked>,
): Move<Asked> {
  return asking.asked.required ? { kind: "stay" } : passed(questions, asking, answers);
}

/** Whether a key pressed in a question does what Next does: Enter, but in the message, whose Enter starts a new line,
 * Ctrl+Enter. */
export function pressesNext(kind: QuestionKind, press: Press): boolean {
  return press.enter && (kind !== QuestionKindMessage || press.control);
}

/** The question asked passed: the next one the reader has not passed asked, or the letter sent where none is left. */
function passed<Asked extends Question>(
  questions: readonly Asked[],
  asking: Asking<Asked>,
  answers: Answers<Asked>,
): Move<Asked> {
  const onward = onwardOf(questions, asking, answers);
  if (onward === undefined) {
    return { kind: "send" };
  }
  return { kind: "ask", asking: { asked: onward, passed: new Set([...asking.passed, asking.asked]) } };
}

/** The first question after the one asked that is asked and that the reader has not passed: the next, or, from one
 * asked again, one asked since they passed its place, else where they had got to; none past the last. */
function onwardOf<Asked extends Question>(
  questions: readonly Asked[],
  asking: Asking<Asked>,
  answers: Answers<Asked>,
): Asked | undefined {
  return questions
    .slice(questions.indexOf(asking.asked) + 1)
    .find((later) => isAsked(later, answers) && !asking.passed.has(later));
}

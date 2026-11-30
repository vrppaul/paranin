// The form's questions asked one at a time (DESIGN.md, Form), with no page to touch: which question is asked, which
// stand as the lines of what was answered or skipped, what Next and Skip do on each, and which keys do what Next does.
// A question is whatever the caller holds of it, so a move names the question itself, never its place.

/** How a question is answered, as the server marks it: a line typed, a choice, the salary's bracket and currency, or
 * the message's box. */
export type QuestionKind = "line" | "choice" | "salary" | "message";

/** A question of the form: how it is answered, and whether a letter must answer it. */
export interface Question {
  kind: QuestionKind;
  required: boolean;
}

/** Where the asking stands: the question asked, and the furthest one the reader has got to, which the asked one is
 * when the reader has not gone back. */
export interface Asking<Asked extends Question> {
  asked: Asked;
  furthest: Asked;
}

/** What the reader has answered so far: the questions that hold an answer, and whether the salary is asked, as it is
 * of one subject alone. */
export interface Answers<Asked extends Question> {
  answered: ReadonlySet<Asked>;
  salaryAsked: boolean;
}

/** The buttons at the form's foot: whether Skip stands, as on an optional question alone; whether Next waits, as on an
 * optional question unanswered, so the two never do one thing; and whether Next sends, as on the last question. */
export interface Buttons {
  skips: boolean;
  waits: boolean;
  sends: boolean;
}

/** What a press on Next or Skip does: nothing; says that a required question is unanswered; sends the letter; or asks
 * another question. */
export type Move<Asked extends Question> =
  { kind: "stay" } | { kind: "refuse" } | { kind: "send" } | { kind: "ask"; asking: Asking<Asked> };

/** A key pressed in a question: whether it is Enter, and whether Ctrl or ⌘ is held with it. */
export interface Press {
  enter: boolean;
  control: boolean;
}

// The one kind of question asked of one subject alone, and the one whose box takes Enter as a new line
const SALARY_KIND: QuestionKind = "salary";
const MESSAGE_KIND: QuestionKind = "message";

/** Whether a question is asked at all: the salary only while its subject is chosen. */
export function isAsked<Asked extends Question>(question: Asked, answers: Answers<Asked>): boolean {
  return question.kind !== SALARY_KIND || answers.salaryAsked;
}

/** The questions a reader has passed, each standing as a line where it was asked: every one asked up to the furthest,
 * but the one asked now. */
export function passedOf<Asked extends Question>(
  questions: readonly Asked[],
  asking: Asking<Asked>,
  answers: Answers<Asked>,
): Asked[] {
  const furthest = questions.indexOf(asking.furthest);
  return questions.filter(
    (question, place) => place <= furthest && question !== asking.asked && isAsked(question, answers),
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
    sends: followingOf(questions, asked, answers) === undefined,
  };
}

/** What Next does: waits on an optional question unanswered, refuses a required one, sends from the last, and asks
 * the next question otherwise. */
export function nextOf<Asked extends Question>(
  questions: readonly Asked[],
  asking: Asking<Asked>,
  answers: Answers<Asked>,
): Move<Asked> {
  if (!answers.answered.has(asking.asked)) {
    return asking.asked.required ? { kind: "refuse" } : { kind: "stay" };
  }
  return onwardOf(questions, asking, answers);
}

/** What Skip does: nothing on a required question; on an optional one, what Next would with it answered. */
export function skipOf<Asked extends Question>(
  questions: readonly Asked[],
  asking: Asking<Asked>,
  answers: Answers<Asked>,
): Move<Asked> {
  return asking.asked.required ? { kind: "stay" } : onwardOf(questions, asking, answers);
}

/** Whether a key pressed in a question does what Next does: Enter, but in the message, whose Enter starts a new line,
 * Ctrl+Enter. */
export function pressesNext(kind: QuestionKind, press: Press): boolean {
  return press.enter && (kind !== MESSAGE_KIND || press.control);
}

/** Past a question answered or skipped: the letter sent from the last; back to where the reader had got to from one
 * asked again, or to the first asked after it where that one is asked no more; else the next question asked. */
function onwardOf<Asked extends Question>(
  questions: readonly Asked[],
  asking: Asking<Asked>,
  answers: Answers<Asked>,
): Move<Asked> {
  const wentBack = questions.indexOf(asking.asked) < questions.indexOf(asking.furthest);
  const resumed = wentBack ? askedFrom(questions, asking.furthest, answers) : undefined;
  const onward = resumed ?? followingOf(questions, asking.asked, answers);
  if (onward === undefined) {
    return { kind: "send" };
  }
  const furthest = questions.indexOf(onward) > questions.indexOf(asking.furthest) ? onward : asking.furthest;
  return { kind: "ask", asking: { asked: onward, furthest } };
}

/** The first question asked after one, none past the last. */
function followingOf<Asked extends Question>(
  questions: readonly Asked[],
  question: Asked,
  answers: Answers<Asked>,
): Asked | undefined {
  return questions.slice(questions.indexOf(question) + 1).find((later) => isAsked(later, answers));
}

/** The first question asked from one on, itself where it is asked. */
function askedFrom<Asked extends Question>(
  questions: readonly Asked[],
  question: Asked,
  answers: Answers<Asked>,
): Asked | undefined {
  return questions.slice(questions.indexOf(question)).find((later) => isAsked(later, answers));
}

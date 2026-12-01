// The form in the Dialog asked one question at a time (DESIGN.md, Form and FormStates), over the markup
// internal/face/html draws with every question at once, as a browser without the script shows it and the contact page
// sends it. Each question passed stands as its line, ✓ and its answer or – and skipped, which a press asks again; Skip
// and Next pass it, Next sending from the last. The letter goes by fetch, its answer read as the host writes it
// (domain/clientdata.ts): sent, refused by its problems, or not sent and why. Every word shown is the server's, drawn
// hidden until it is wanted.

import {
  QuestionKindChoice,
  QuestionKindLine,
  QuestionKindMessage,
  QuestionKindSalary,
  type LetterAnswer,
  type Problem,
  type QuestionKind,
} from "../domain/clientdata";
import {
  buttonsOf,
  firstAsking,
  isAsked,
  linesOf,
  nextOf,
  pressesNext,
  skipOf,
  type Answers,
  type Asking,
  type Buttons,
  type Move,
  type Question,
} from "../domain/form";
import { ProblemKindNameMalformed, ProblemKindNameMissing } from "../domain/problemkinds";
import { WRITE_DIALOG } from "./writedialog";

// The parts as the server draws them: the Dialog's form; each question and the line it leaves, that line's marks of
// answered and skipped, its answer and its skipped word; the words of a problem and of a letter not sent; the form's
// foot and its two buttons; the keys that send from the message; and what a letter sent shows, the writer's mail in it
const FORM = '[data-part="write-form"]';
const QUESTION = '[data-part="question"]';
const ANSWERED = '[data-part="answered"]';
const ANSWERED_MARK = '[data-part="answered-mark"]';
const SKIPPED_MARK = '[data-part="skipped-mark"]';
const ANSWER = '[data-part="answer"]';
const SKIPPED_WORD = '[data-part="skipped-word"]';
const PROBLEM = '[data-part="problem"]';
const NOT_SENT = '[data-part="not-sent"]';
const NOT_SENT_OTHERWISE = '[data-part="not-sent"][data-otherwise]';
const FOOT = '[data-part="write-foot"]';
const SKIP = '[data-part="skip"]';
const NEXT = '[data-part="next"]';
const SEND_KEYS = '[data-part="send-keys"]';
const SENT = '[data-part="sent"]';
const SENT_MAIL = '[data-part="sent-mail"]';

// What a question answers by: its inputs, the choices among them chosen, and the subject the salary is asked of chosen
const ANSWERING = "input, textarea";
const CHOSEN = "input:checked";
const SALARY_ASKED = "[data-asks-salary]:checked";

// How each kind of question is answered, as the server marks it: typed, or chosen
const KINDS: Readonly<Record<QuestionKind, "typed" | "chosen">> = {
  [QuestionKindLine]: "typed",
  [QuestionKindMessage]: "typed",
  [QuestionKindChoice]: "chosen",
  [QuestionKindSalary]: "chosen",
};

// The key code a browser gives a key an input method holds (UI Events, keyCode), which WebKit gives the Enter that ends
// a composed word without saying it composes
const IME_KEY = 229;

// The mark the form carries while the script asks it, which the stylesheet lays it out by
const ASKING_MARK = "data-asking";
// What stands between the words of a question's choices, as the server joins a salary's
const WORD_SPACE = " ";
// What joins the ids an input is described by
const ID_SPACE = " ";

// How the letter is sent, as the contact page takes it: posted as the form would post it, the answer asked for in
// JSON, which a letter refused answers with its status of its own
const POSTED = "POST";
const ANSWER_TYPE = "application/json";
const REFUSED_STATUS = 422;

/** Posts to an address, as fetch does. */
export type Post = (address: string, init: RequestInit) => Promise<Response>;

/** A question of the form as the page draws it: how it is answered and whether it must be, what asks it and the line
 * it leaves, the field that answers it, and the names of all the fields it answers, that one among them. */
interface DrawnQuestion extends Question {
  element: HTMLElement;
  line: HTMLElement;
  field: string;
  fields: readonly string[];
}

/** The words Next shows: Next, Send on the last question, and the busy words while it sends. */
interface NextWords {
  next: string;
  send: string;
  busy: string;
}

/** The parts of the Dialog the asking runs over, each as the server draws it. */
interface FormParts {
  form: HTMLFormElement;
  questions: readonly DrawnQuestion[];
  first: DrawnQuestion;
  foot: HTMLElement;
  skip: HTMLElement;
  next: HTMLElement;
  nextWords: NextWords;
  sent: HTMLElement;
  sentMail: HTMLElement;
}

/** Asks the page's form one question at a time and sends its letter by a post, where the page has the Dialog drawn
 * whole; otherwise the form stays as the server drew it, every question at once. */
export function startForm(page: Document, post: Post): void {
  const parts = formPartsOf(page);
  if (parts !== undefined) {
    new FormAsking(parts, post).start();
  }
}

/** The parts of the page's Dialog, none where any is missing. */
function formPartsOf(page: Document): FormParts | undefined {
  const dialog = page.querySelector(WRITE_DIALOG);
  const form = dialog?.querySelector<HTMLFormElement>(FORM) ?? null;
  if (dialog === null || form === null) {
    return undefined;
  }
  const questions = questionsOf(form);
  const first = questions?.[0];
  const foot = form.querySelector<HTMLElement>(FOOT);
  const skip = form.querySelector<HTMLElement>(SKIP);
  const next = form.querySelector<HTMLElement>(NEXT);
  const sent = dialog.querySelector<HTMLElement>(SENT);
  const sentMail = sent?.querySelector<HTMLElement>(SENT_MAIL);
  const nextWords = next === null ? undefined : nextWordsOf(next);
  if (
    questions === undefined ||
    first === undefined ||
    foot === null ||
    skip === null ||
    next === null ||
    nextWords === undefined ||
    sent === null ||
    sentMail === null ||
    sentMail === undefined
  ) {
    return undefined;
  }
  return { form, questions, first, foot, skip, next, nextWords, sent, sentMail };
}

/** The form's questions as the page draws them, none where one cannot be read. */
function questionsOf(form: HTMLFormElement): DrawnQuestion[] | undefined {
  const questions = [...form.querySelectorAll<HTMLElement>(QUESTION)].map((element) => questionOf(form, element));
  return questions.every((question) => question !== undefined) ? questions : undefined;
}

/** A question as the page draws it, none where its kind is not one the form knows or it has no line. */
function questionOf(form: HTMLFormElement, element: HTMLElement): DrawnQuestion | undefined {
  const { kind, field } = element.dataset;
  const line = field === undefined ? null : form.querySelector<HTMLElement>(`${ANSWERED}[data-field="${field}"]`);
  if (!isQuestionKind(kind) || line === null) {
    return undefined;
  }
  const fields = [...element.querySelectorAll<HTMLInputElement>(ANSWERING)].map((input) => input.name);
  return {
    kind,
    required: Object.hasOwn(element.dataset, "required"),
    element,
    line,
    field: element.dataset["field"] ?? "",
    fields: [...new Set(fields)],
  };
}

/** Whether a kind the page marks a question with is one the form knows. */
function isQuestionKind(kind: string | undefined): kind is QuestionKind {
  return kind !== undefined && Object.hasOwn(KINDS, kind);
}

/** The words Next shows, as the server writes them on it, none where one is missing. */
function nextWordsOf(next: HTMLElement): NextWords | undefined {
  const { next: nextWord, send, busy } = next.dataset;
  if (nextWord === undefined || send === undefined || busy === undefined) {
    return undefined;
  }
  return { next: nextWord, send, busy };
}

/** Where the form's letter stands: asked, on its way, or sent, which the form then shows for good. */
type Stage = "asking" | "sending" | "sent";

/** The form asked one question at a time: where the asking stands, and where its letter does. */
class FormAsking {
  private asking: Asking<DrawnQuestion>;
  private stage: Stage = "asking";

  constructor(
    private readonly parts: FormParts,
    private readonly post: Post,
  ) {
    this.asking = firstAsking(parts.first);
  }

  /** Turns the form to one question at a time and listens to what the reader does in it. */
  start(): void {
    const { form, skip } = this.parts;
    form.toggleAttribute(ASKING_MARK, true);
    for (const keys of form.querySelectorAll<HTMLElement>(SEND_KEYS)) {
      keys.hidden = false;
    }
    this.render();
    form.addEventListener("submit", (event) => this.submitted(event));
    form.addEventListener("keydown", (event) => this.pressed(event));
    form.addEventListener("input", (event) => this.changed(event));
    form.addEventListener("change", (event) => this.changed(event));
    form.addEventListener("click", (event) => this.pressedLine(event));
    skip.addEventListener("click", () => this.skipped());
  }

  /** Next, which the form's own submit is, so Enter on a line does what it does: the form posts nothing itself. */
  private submitted(event: SubmitEvent): void {
    event.preventDefault();
    this.move(nextOf(this.parts.questions, this.asking, this.answers()));
  }

  /** What the reader has answered, as the form's fields hold it now or as a caller read them: each question whose own
   * field holds a value, as the letter reads it, those of them with a fault the page finds, and whether the salary is
   * asked. */
  private answers(filled = new FormData(this.parts.form)): Answers<DrawnQuestion> {
    const { form, questions } = this.parts;
    const answered = questions.filter((question) => isAnswered(question, filled));
    const faulty = answered.filter((question) => faultsOf(question, filled).length > 0);
    return {
      answered: new Set(answered),
      faulty: new Set(faulty),
      salaryAsked: form.querySelector(SALARY_ASKED) !== null,
    };
  }

  /** Draws the form as its state says: while it asks or sends, the question asked alone, each line that stands, and the
   * foot's buttons, Next busy while the letter goes; once sent, every question asked as its line, and what happened in
   * place of the foot. */
  private render(): void {
    const { form, questions, foot, skip, next, nextWords, sent, sentMail } = this.parts;
    const filled = new FormData(form);
    const answers = this.answers(filled);
    const isSent = this.stage === "sent";
    const lines = isSent
      ? questions.filter((question) => isAsked(question, answers))
      : linesOf(questions, this.asking, answers);
    for (const question of questions) {
      question.element.hidden = isSent || question !== this.asking.asked;
      showLine(question, lines.includes(question));
    }
    const buttons = buttonsOf(questions, this.asking, answers);
    skip.hidden = this.stage !== "asking" || !buttons.skips;
    next.textContent = nextWordOf(this.stage, buttons, nextWords);
    markTrue(next, "aria-busy", this.stage === "sending");
    markTrue(next, "aria-disabled", this.stage === "asking" && buttons.waits);
    foot.hidden = isSent;
    form.inert = isSent;
    sent.hidden = !isSent;
    sentMail.textContent = textOf(filled, sentMail.dataset["field"] ?? "");
  }

  /** Does what a press on Next or Skip, or on a question's line, comes to while the form asks; nothing while its letter
   * goes or once it has gone. */
  private move(move: Move<DrawnQuestion>): void {
    if (this.stage !== "asking") {
      return;
    }
    switch (move.kind) {
      case "stay":
        return;
      case "refuse":
        showProblems(
          this.parts.form,
          wordsOf(this.parts.form, refusalsOf(this.asking.asked, new FormData(this.parts.form))),
        );
        focusAnswer(this.asking.asked);
        return;
      case "send":
        void this.send();
        return;
      case "ask":
        this.ask(move.asking);
    }
  }

  /** Asks a question, the keys going to its answer. */
  private ask(asking: Asking<DrawnQuestion>): void {
    this.asking = asking;
    this.render();
    focusAnswer(asking.asked);
  }

  /** Skip: forgets what the question asked holds, so a skip never sends an answer, and passes it. */
  private skipped(): void {
    const { asked } = this.asking;
    for (const input of asked.element.querySelectorAll<HTMLInputElement | HTMLTextAreaElement>(ANSWERING)) {
      forget(input);
    }
    for (const field of asked.fields) {
      hideProblems(this.parts.form, field);
    }
    this.move(skipOf(this.parts.questions, this.asking, this.answers()));
  }

  /** Enter does what Next does, Ctrl+Enter in the message, whose Enter starts a new line; but on an optional question
   * unanswered what Skip does, where the Next button, pressed itself, waits; and not the Enter that ends a word an
   * input method composes, which is the method's, as the browser says, or WebKit by its key code. */
  private pressed(event: KeyboardEvent): void {
    const question = this.parts.questions.find(
      (candidate) => event.target instanceof Node && candidate.element.contains(event.target),
    );
    const press = { enter: event.key === "Enter", control: event.ctrlKey || event.metaKey };
    // eslint-disable-next-line @typescript-eslint/no-deprecated -- WebKit says a composed Enter by this alone (MDN, keydown)
    const composing = event.isComposing || event.keyCode === IME_KEY;
    if (composing || question === undefined || !pressesNext(question.kind, press)) {
      return;
    }
    event.preventDefault();
    const answers = this.answers();
    if (buttonsOf(this.parts.questions, this.asking, answers).waits) {
      this.skipped();
      return;
    }
    this.move(nextOf(this.parts.questions, this.asking, answers));
  }

  /** An answer changed: what was wrong with its field is said no more, and the form is drawn again with it. The
   * message tells its change once it loses the focus, which may be after its letter has gone. */
  private changed(event: Event): void {
    if (event.target instanceof HTMLInputElement || event.target instanceof HTMLTextAreaElement) {
      hideProblems(this.parts.form, event.target.name);
    }
    this.render();
  }

  /** A press on a question's line asks it again. */
  private pressedLine(event: MouseEvent): void {
    const line = event.target instanceof Element ? event.target.closest(ANSWERED) : null;
    const question = this.parts.questions.find((candidate) => candidate.line === line);
    if (question !== undefined) {
      this.move({ kind: "ask", asking: { asked: question, passed: this.asking.passed } });
    }
  }

  /** Sends the letter, Next busy while it goes, and shows what came of it. */
  private async send(): Promise<void> {
    const { form, sent } = this.parts;
    hideProblems(form);
    hideNotSent(form);
    this.stage = "sending";
    this.render();
    const answer = await this.posted();
    switch (answer.status) {
      case "sent":
        this.stage = "sent";
        this.render();
        sent.focus();
        return;
      case "refused":
        this.stage = "asking";
        this.refused(answer.problems);
        return;
      case "not-sent":
        this.stage = "asking";
        this.notSent(answer.reason);
    }
  }

  /** What came of the letter posted as the form would post it: not sent, with nothing said why, where no answer came. */
  private async posted(): Promise<PostedAnswer> {
    const { form } = this.parts;
    try {
      const response = await this.post(form.action, {
        method: POSTED,
        headers: { Accept: ANSWER_TYPE },
        body: bodyOf(form),
      });
      return answerOf(response, await readAnswer(response));
    } catch {
      return { status: "not-sent", reason: undefined };
    }
  }

  /** Refused: the words of each problem stand under its question, and the first question refused is asked again. */
  private refused(problems: readonly Problem[]): void {
    const { form, questions } = this.parts;
    const shown = wordsOf(form, problems);
    showProblems(form, shown);
    const first = questions.find((question) => shown.some((words) => question.element.contains(words)));
    if (first === undefined) {
      this.notSent(undefined);
      return;
    }
    this.ask({ asked: first, passed: this.asking.passed });
  }

  /** Not sent: the words for why stand over the buttons, those for a letter not kept where nothing says why, and Next
   * sends again. */
  private notSent(reason: string | undefined): void {
    const { form } = this.parts;
    const said =
      (reason === undefined ? null : form.querySelector<HTMLElement>(`${NOT_SENT}[data-reason="${reason}"]`)) ??
      form.querySelector<HTMLElement>(NOT_SENT_OTHERWISE);
    if (said !== null) {
      said.hidden = false;
    }
    this.render();
  }
}

/** The words Next shows: busy while the letter goes; else Send where it sends, Next where another question follows. */
function nextWordOf(stage: Stage, buttons: Buttons, words: NextWords): string {
  switch (stage) {
    case "sending":
      return words.busy;
    case "asking":
    case "sent":
      return buttons.sends ? words.send : words.next;
  }
}

/** Marks an element with an ARIA state of true where it holds, and takes the mark away where it does not, since a
 * state written false is read as no state at all. */
function markTrue(element: HTMLElement, state: string, holds: boolean): void {
  if (holds) {
    element.setAttribute(state, "true");
  } else {
    element.removeAttribute(state);
  }
}

/** What came of a letter posted: sent, refused by its problems, or not sent and why, where the host said. */
type PostedAnswer =
  | { status: "sent" }
  | { status: "refused"; problems: readonly Problem[] }
  | { status: "not-sent"; reason: string | undefined };

/** What a response to a letter posted comes to, by its status and the answer it holds. */
function answerOf(response: Response, answer: LetterAnswer): PostedAnswer {
  if (response.ok) {
    return { status: "sent" };
  }
  if (response.status === REFUSED_STATUS) {
    return { status: "refused", problems: answer.problems ?? [] };
  }
  return { status: "not-sent", reason: answer.reason };
}

/** The answer a response holds, an empty one where it holds no JSON. */
async function readAnswer(response: Response): Promise<LetterAnswer> {
  try {
    return (await response.json()) as LetterAnswer;
  } catch {
    return {};
  }
}

/** The form's fields as the form itself posts them, as text, since the form holds no file and the host takes none. */
function bodyOf(form: HTMLFormElement): URLSearchParams {
  const body = new URLSearchParams();
  for (const [name, value] of new FormData(form)) {
    if (typeof value === "string") {
      body.append(name, value);
    }
  }
  return body;
}

/** The text a field of a form holds, trimmed, empty where it holds none. */
function textOf(filled: FormData, field: string): string {
  const value = filled.get(field);
  return typeof value === "string" ? value.trim() : "";
}

/** Whether a question is answered, as the letter reads it: the field that answers it holds a value, which a salary's
 * bracket alone does, a currency chosen with none being no answer. */
function isAnswered(question: DrawnQuestion, filled: FormData): boolean {
  return textOf(filled, question.field) !== "";
}

/** What the page finds wrong with a question answered: a line that is no form the pattern its input carries takes, and
 * a field of the question empty where its first holds an answer, as a currency with a bracket chosen. */
function faultsOf(question: DrawnQuestion, filled: FormData): Problem[] {
  const faults: Problem[] = [];
  for (const input of question.element.querySelectorAll<HTMLInputElement>(ANSWERING)) {
    if (input.validity.patternMismatch) {
      faults.push({ field: input.name, kind: ProblemKindNameMalformed });
    }
  }
  if (isAnswered(question, filled)) {
    const empty = question.fields.filter((field) => textOf(filled, field) === "");
    faults.push(...empty.map((field) => ({ field, kind: ProblemKindNameMissing })));
  }
  return faults;
}

/** Why a question asked cannot be passed: its answer missing where there is none, else what the page finds wrong. */
function refusalsOf(question: DrawnQuestion, filled: FormData): Problem[] {
  return isAnswered(question, filled)
    ? faultsOf(question, filled)
    : [{ field: question.field, kind: ProblemKindNameMissing }];
}

/** The words the form draws for problems, each by its field and its kind. */
function wordsOf(form: HTMLFormElement, problems: readonly Problem[]): HTMLElement[] {
  return problems.flatMap((problem) => [
    ...form.querySelectorAll<HTMLElement>(`${PROBLEM}[data-field="${problem.field}"][data-problem="${problem.kind}"]`),
  ]);
}

/** Shows a question's line, ✓ and its answer or – and skipped where it holds none, or hides it. */
function showLine(question: DrawnQuestion, shown: boolean): void {
  const { line } = question;
  line.hidden = !shown;
  if (!shown) {
    return;
  }
  const answer = answerWordsOf(question);
  const answered = answer !== "";
  hidePart(line, ANSWERED_MARK, !answered);
  hidePart(line, ANSWER, !answered);
  hidePart(line, SKIPPED_MARK, answered);
  hidePart(line, SKIPPED_WORD, answered);
  const answerPart = line.querySelector(ANSWER);
  if (answerPart !== null) {
    answerPart.textContent = answer;
  }
}

/** Hides a part of a line, or shows it. */
function hidePart(line: HTMLElement, selector: string, hidden: boolean): void {
  const part = line.querySelector<HTMLElement>(selector);
  if (part !== null) {
    part.hidden = hidden;
  }
}

/** A question's answer in words, as its line shows it: what is typed, or the words of each choice chosen, each after
 * the name of the group it is chosen in where that is one of the question's own, as `in` before a currency. */
function answerWordsOf(question: DrawnQuestion): string {
  const { element } = question;
  switch (KINDS[question.kind]) {
    case "typed":
      return element.querySelector<HTMLInputElement | HTMLTextAreaElement>(ANSWERING)?.value.trim() ?? "";
    case "chosen":
      return [...element.querySelectorAll<HTMLInputElement>(CHOSEN)]
        .map((input) => choiceWordsOf(input, element))
        .join(WORD_SPACE);
  }
}

/** A choice chosen in words: its label's, after its group's name where the group is one inside the question. */
function choiceWordsOf(input: HTMLInputElement, question: HTMLElement): string {
  const label = input.labels?.[0]?.textContent.trim() ?? "";
  const group = input.closest("fieldset");
  const groupName = group === null || group === question ? undefined : group.querySelector("legend")?.textContent;
  return groupName === undefined ? label : `${groupName.trim()}${WORD_SPACE}${label}`;
}

/** Forgets an input's answer: a choice unchosen, a line or the message emptied. */
function forget(input: HTMLInputElement | HTMLTextAreaElement): void {
  if (input instanceof HTMLInputElement && input.type === "radio") {
    input.checked = false;
    return;
  }
  input.value = "";
}

/** Gives the keys to a question's answer: its choice chosen, else its first input. */
function focusAnswer(question: DrawnQuestion): void {
  const target =
    question.element.querySelector<HTMLElement>(CHOSEN) ?? question.element.querySelector<HTMLElement>(ANSWERING);
  target?.focus();
}

/** Shows the words of problems, each field it says of marked wrong and described by them. */
function showProblems(form: HTMLFormElement, shown: readonly HTMLElement[]): void {
  for (const words of shown) {
    words.hidden = false;
    for (const input of inputsOf(form, words.dataset["field"])) {
      input.setAttribute("aria-invalid", "true");
      describe(input, words.id, true);
    }
  }
}

/** Hides the words of the problems of a field, or of every field where none is named, its inputs marked right again. */
function hideProblems(form: HTMLFormElement, field?: string): void {
  for (const words of form.querySelectorAll<HTMLElement>(PROBLEM)) {
    if (field !== undefined && words.dataset["field"] !== field) {
      continue;
    }
    words.hidden = true;
    for (const input of inputsOf(form, words.dataset["field"])) {
      input.removeAttribute("aria-invalid");
      describe(input, words.id, false);
    }
  }
}

/** Hides the words of a letter not sent. */
function hideNotSent(form: HTMLFormElement): void {
  for (const said of form.querySelectorAll<HTMLElement>(NOT_SENT)) {
    said.hidden = true;
  }
}

/** The inputs of a field of the form. */
function inputsOf(form: HTMLFormElement, field: string | undefined): HTMLElement[] {
  return [...form.querySelectorAll<HTMLElement>(ANSWERING)].filter(
    (input) => field !== undefined && input.getAttribute("name") === field,
  );
}

/** Adds the id of words to what an input is described by, or takes it away. */
function describe(input: HTMLElement, wordsID: string, described: boolean): void {
  const ids = (input.getAttribute("aria-describedby") ?? "")
    .split(ID_SPACE)
    .filter((known) => known !== "" && known !== wordsID);
  input.setAttribute("aria-describedby", [...ids, ...(described ? [wordsID] : [])].join(ID_SPACE));
}

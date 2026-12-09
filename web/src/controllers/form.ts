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
  type CheckedAnswers,
  type Buttons,
  type Move,
  type Question,
} from "../domain/form";
import { suggestionOf } from "../domain/mailtypo";
import { ProblemKindMalformed, ProblemKindMissing } from "../domain/letter";
import { FormSigns, type Clock } from "./formsigns";
import { WRITE_DIALOG, WRITE_FORM } from "./writedialog";

// The parts as the server draws them: each question and the line it leaves, that line's marks of answered and skipped,
// its answer and its skipped word; the words of a problem and of a letter not sent; the form's foot and its two
// buttons; the keys that send from the message; and what a letter sent shows, the writer's mail in it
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
// The address offered for a mistyped mail, and the button in it that takes the address
const TYPO = '[data-part="typo"]';
const TYPO_TAKE = '[data-part="typo-take"]';
// What stands between the domains the server hands the script in the hint's `data-domains` and `data-never-corrected`
const DOMAINS_JOINT = " ";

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
  typo: TypoHint | null;
}

/** The address offered for a mistyped answer as the page draws it, hidden until offered: the paragraph, the button in
 * it that takes the address, and the domains the answer is compared with, read once, as the server hands them. */
interface TypoHint {
  element: HTMLElement;
  take: HTMLElement;
  common: readonly string[];
  neverCorrected: readonly string[];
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

/** Asks the page's form one question at a time and sends its letter by a post, saying how it was written, its page's
 * time read by a clock, where the page has the Dialog drawn whole; otherwise the form stays as the server drew it,
 * every question at once. */
export function startForm(page: Document, post: Post, clock: Clock): void {
  const parts = formPartsOf(page);
  if (parts !== undefined) {
    new FormAsking(parts, post, new FormSigns(parts.form, clock)).start();
  }
}

/** The parts of the page's Dialog, none where any is missing. */
function formPartsOf(page: Document): FormParts | undefined {
  const dialog = page.querySelector(WRITE_DIALOG);
  const form = dialog?.querySelector<HTMLFormElement>(WRITE_FORM) ?? null;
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
    typo: typoHintOf(element),
  };
}

/** The address offered for a question's answer as the page draws it, none where it draws none or lacks a part. */
function typoHintOf(question: HTMLElement): TypoHint | null {
  const element = question.querySelector<HTMLElement>(TYPO);
  const take = element?.querySelector<HTMLElement>(TYPO_TAKE) ?? null;
  const common = element?.dataset["domains"];
  const neverCorrected = element?.dataset["neverCorrected"];
  if (element === null || take === null || common === undefined || neverCorrected === undefined) {
    return null;
  }
  return {
    element,
    take,
    common: common.split(DOMAINS_JOINT),
    neverCorrected: neverCorrected.split(DOMAINS_JOINT),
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
  /** The answer each question was last offered a correction for, so Next on it again passes it as typed. */
  private readonly offered = new Map<DrawnQuestion, string>();

  constructor(
    private readonly parts: FormParts,
    private readonly post: Post,
    private readonly signs: FormSigns,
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
    form.addEventListener("click", (event) => this.pressedOfferOrLine(event));
    skip.addEventListener("click", () => this.skipped());
  }

  /** Next, which the form's own submit is, so Enter on a line does what it does: the form posts nothing itself. */
  private submitted(event: SubmitEvent): void {
    event.preventDefault();
    this.move(nextOf(this.parts.questions, this.asking, this.answersToCheck()));
  }

  /** What the reader has answered, as the form's fields hold it now or as a caller read them: each question whose own
   * field holds a value, as the letter reads it, and whether the salary is asked; what is wrong or mistyped, which only
   * a press on Next looks for (answersToCheck), is not looked for at each key. */
  private answers(filled = new FormData(this.parts.form)): Answers<DrawnQuestion> {
    const { form, questions } = this.parts;
    return {
      answered: new Set(questions.filter((question) => isAnswered(question, filled))),
      salaryAsked: form.querySelector(SALARY_ASKED) !== null,
    };
  }

  /** What the reader has answered, as a press on Next reads it: besides each answer, those with a fault the page finds,
   * and those of the rest that look mistyped and have not been offered a correction for the answer they hold. */
  private answersToCheck(): CheckedAnswers<DrawnQuestion> {
    const filled = new FormData(this.parts.form);
    const answers = this.answers(filled);
    const answered = [...answers.answered];
    const faulty = answered.filter((question) => faultsOf(question, filled).length > 0);
    const mistyped = answered.filter(
      (question) =>
        !faulty.includes(question) &&
        suggestionFor(question, filled) !== undefined &&
        this.offered.get(question) !== textOf(filled, question.field),
    );
    return { ...answers, faulty: new Set(faulty), mistyped: new Set(mistyped) };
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
        this.refuse(refusalsOf(this.asking.asked, new FormData(this.parts.form)));
        return;
      case "suggest":
        this.suggest(this.asking.asked);
        return;
      case "send":
        void this.send();
        return;
      case "ask":
        this.ask(move.asking);
    }
  }

  /** Says what is wrong with the answer asked, the keys going to the field the first problem names. */
  private refuse(problems: readonly Problem[]): void {
    showProblems(this.parts.form, wordsOf(this.parts.form, problems));
    focusAnswer(this.asking.asked, problems[0]?.field);
  }

  /** Offers the address a mistyped answer may have been meant as, noting the answer it was offered for, which stays
   * asked, the keys on it. */
  private suggest(question: DrawnQuestion): void {
    const filled = new FormData(this.parts.form);
    const suggestion = suggestionFor(question, filled);
    if (suggestion === undefined || question.typo === null) {
      return;
    }
    question.typo.take.textContent = suggestion;
    question.typo.element.hidden = false;
    describeAnswer(question, question.typo.element.id, true);
    this.offered.set(question, textOf(filled, question.field));
    focusAnswer(question);
  }

  /** Takes the address offered into the answer, and hides the offer, the keys on the answer. */
  private take(question: DrawnQuestion, address: string): void {
    const input = question.element.querySelector<HTMLInputElement>(ANSWERING);
    if (input === null) {
      return;
    }
    input.value = address;
    hideProblems(this.parts.form, input.name);
    hideTypo(question);
    this.render();
    focusAnswer(question);
  }

  /** Asks a question, the keys going to its answer, no address offered for any. */
  private ask(asking: Asking<DrawnQuestion>, field?: string): void {
    for (const question of this.parts.questions) {
      hideTypo(question);
    }
    this.asking = asking;
    this.render();
    focusAnswer(asking.asked, field);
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
    // Enter on a button presses it, the one that takes the address offered among them
    if (
      composing ||
      question === undefined ||
      event.target instanceof HTMLButtonElement ||
      !pressesNext(question.kind, press)
    ) {
      return;
    }
    event.preventDefault();
    const answers = this.answersToCheck();
    if (buttonsOf(this.parts.questions, this.asking, answers).waits) {
      this.skipped();
      return;
    }
    this.move(nextOf(this.parts.questions, this.asking, answers));
  }

  /** An answer changed: what was wrong with its field is said no more, and the form is drawn again with it. The
   * message tells its change once it loses the focus, which may be after its letter has gone. */
  private changed(event: Event): void {
    const changed = event.target;
    if (changed instanceof HTMLInputElement || changed instanceof HTMLTextAreaElement) {
      hideProblems(this.parts.form, changed.name);
      // typing takes the offer away, but not the change a press on it brings, as the answer loses the focus to it
      if (event.type === "input") {
        for (const question of this.parts.questions.filter((candidate) => candidate.element.contains(changed))) {
          hideTypo(question);
        }
      }
    }
    this.render();
  }

  /** A press on the button that takes the address offered takes it; a press on a question's line asks it again. */
  private pressedOfferOrLine(event: MouseEvent): void {
    const target = event.target instanceof Element ? event.target : null;
    const take = target?.closest<HTMLElement>(TYPO_TAKE) ?? null;
    const offering = this.parts.questions.find((candidate) => take !== null && candidate.element.contains(take));
    if (offering !== undefined && take !== null) {
      this.take(offering, take.textContent);
      return;
    }
    const line = target?.closest(ANSWERED) ?? null;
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

  /** What came of the letter posted as the form would post it, saying how it was written: not sent, with nothing said
   * why, where no answer came. */
  private async posted(): Promise<PostedAnswer> {
    const { form } = this.parts;
    this.signs.stamp();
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
    const named = problems.find((problem) => first.fields.includes(problem.field));
    this.ask({ asked: first, passed: this.asking.passed }, named?.field);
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

/** The address a question's answer may have been meant as, over the common domains the server hands the script in the
 * question's hint, none where it has no hint or the answer looks as meant. */
function suggestionFor(question: DrawnQuestion, filled: FormData): string | undefined {
  const { typo } = question;
  return typo === null ? undefined : suggestionOf(textOf(filled, question.field), typo.common, typo.neverCorrected);
}

/** Hides the address offered for a question, and takes it from what describes the answer. */
function hideTypo(question: DrawnQuestion): void {
  if (question.typo !== null) {
    question.typo.element.hidden = true;
    describeAnswer(question, question.typo.element.id, false);
  }
}

/** Has the words an answer is described by say, or no longer say, what they name, as the words of a problem do. */
function describeAnswer(question: DrawnQuestion, wordsID: string, described: boolean): void {
  for (const input of question.element.querySelectorAll<HTMLElement>(ANSWERING)) {
    describe(input, wordsID, described);
  }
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
      faults.push({ field: input.name, kind: ProblemKindMalformed });
    }
  }
  if (isAnswered(question, filled)) {
    const empty = question.fields.filter((field) => textOf(filled, field) === "");
    faults.push(...empty.map((field): Problem => ({ field, kind: ProblemKindMissing })));
  }
  return faults;
}

/** Why a question asked cannot be passed: its answer missing where there is none, else what the page finds wrong. */
function refusalsOf(question: DrawnQuestion, filled: FormData): Problem[] {
  return isAnswered(question, filled)
    ? faultsOf(question, filled)
    : [{ field: question.field, kind: ProblemKindMissing }];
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

/** Gives the keys to a question's answer: the field a problem names where one does, else the question's own; in a
 * field its choice chosen, else its first input. */
function focusAnswer(question: DrawnQuestion, field?: string): void {
  const inputs = field === undefined ? [] : [...question.element.querySelectorAll<HTMLElement>(`[name="${field}"]`)];
  const target =
    inputs.find((input) => input.matches(CHOSEN)) ??
    inputs[0] ??
    question.element.querySelector<HTMLElement>(CHOSEN) ??
    question.element.querySelector<HTMLElement>(ANSWERING);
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

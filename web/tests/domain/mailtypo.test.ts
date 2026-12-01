// The correction offered a mistyped mail, over the cases the Go test runs (internal/letter/testdata/typos.json) and
// the common domains the server draws into the page, never a list of the test's own.
import { readFileSync } from "node:fs";
import { join } from "node:path";
import { expect, test } from "vitest";
import { suggestionOf } from "../../src/domain/mailtypo";
import { drawnPage } from "../drawn";

/** An address of the shared fixture, and the address a reader may have meant by it, empty where none; and, for an
 * address of a domain never corrected, the address the rule offers without that list. */
interface TypoCase {
  address: string;
  suggestion: string;
  withoutTheList?: string;
}

const TYPO_CASES = JSON.parse(
  readFileSync(join(import.meta.dirname, "../../../internal/letter/testdata/typos.json"), "utf8"),
) as TypoCase[];

/** The common mail domains and those never corrected, as the page the server draws hands them to the script. */
function drawnDomains(): { common: string[]; neverCorrected: string[] } {
  const parsed = new DOMParser().parseFromString(drawnPage("/"), "text/html");
  const hint = parsed.querySelector<HTMLElement>('[data-part="typo"]');
  const common = hint?.dataset["domains"];
  const neverCorrected = hint?.dataset["neverCorrected"];
  if (common === undefined || neverCorrected === undefined) {
    throw new Error("the page draws no typo hint");
  }
  return { common: common.split(" "), neverCorrected: neverCorrected.split(" ") };
}

test.each(TYPO_CASES)("the mail $address is offered '$suggestion'", ({ address, suggestion }) => {
  const { common, neverCorrected } = drawnDomains();
  expect(suggestionOf(address, common, neverCorrected) ?? "").toBe(suggestion);
});

test.each(drawnDomains().neverCorrected)(
  "the domain %s, never corrected, is one the rule would otherwise correct, as the fixture says",
  (domain) => {
    const address = `jane@${domain}`;
    const found = TYPO_CASES.find((typoCase) => typoCase.address === address);
    expect(suggestionOf(address, drawnDomains().common, []) ?? "").toBe(found?.withoutTheList);
  },
);

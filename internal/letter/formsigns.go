package letter

// What the page's script says of how a letter was written, in two hidden fields a face's form holds empty and the
// script fills as the letter goes: how long the form's page has been open, in whole milliseconds, as a tab restored
// after a while says; and whether the form came back filled, its fields holding text before any input on the page's
// load, as a reload, which starts that time again, restores them. A host believes either, so such a letter is never
// judged too soon after its visit began; a form posted with no script, or a bot posting straight, says neither. tygo
// writes them for the page's script (tygo.yaml), each a constant of its own, as a block of them it writes as a union.

const FormOpenName = "open_ms"

const FormRestoredName = "restored"

// FormRestoredSaid is what the field of a form come back filled says.
const FormRestoredSaid = "1"

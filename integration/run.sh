#!/bin/sh
# Integration checks for yup-nl, run inside a Debian (GNU coreutils) container.
#
# parity ARGS... — yup-nl reading the sample on stdin must match GNU `nl`.
set -o errexit -o nounset

fails=0
# Sample with a blank line, to exercise body-numbering styles.
sample='alpha

beta'

parity() {
  ours=$(printf '%s\n' "$sample" | yup-nl "$@" 2>/dev/null || true)
  gnu=$(printf '%s\n' "$sample" | nl "$@" 2>/dev/null || true)
  if [ "$ours" = "$gnu" ]; then
    printf 'ok    parity  nl %s < stdin\n' "$*"
  else
    printf 'FAIL  parity  nl %s < stdin\n        gnu:  %s\n        ours: %s\n' "$*" "$gnu" "$ours"
    fails=$((fails + 1))
  fi
}

# --body-numbering a (number all): exact parity with GNU `nl -b a`, including
# the width-6 right-justified field, the TAB separator, and how GNU renders the
# numbered blank line.
parity -b a
# --number-width (-w): narrower field, still matches GNU under -b a.
parity -b a -w 3
# --number-separator (-s): custom separator after the number.
parity -b a -s ': '
# --number-format (-n): left-justified, right-justified, right zero-padded.
parity -b a -n ln
parity -b a -n rn
parity -b a -n rz
# --starting-line-number (-v) and --line-increment (-i).
parity -b a -v 10
parity -b a -i 5
# Combined flags under -b a.
parity -b a -w 4 -n rz -s '|'

# The default style (-b t) numbers the lines that are not empty.
parity
parity -b t
# -b n numbers no line.
parity -b n

if [ "$fails" -ne 0 ]; then
  printf '\n%s check(s) failed\n' "$fails"
  exit 1
fi
printf '\nall checks passed\n'

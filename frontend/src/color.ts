const hexColorPattern = /^#(?:[0-9a-f]{3}|[0-9a-f]{4}|[0-9a-f]{6}|[0-9a-f]{8})$/i
const namedColorPattern = /^[a-z]+$/i
const functionalColorPattern = /^(?:rgb|rgba|hsl|hsla|linear-gradient)\([0-9a-z#,%.+\-\s()/]+\)$/i

export function validColor(value: string) {
  if (value === '') return true
  if (value.length > 512 || /[<>;\\\x00-\x1f\x7f]/.test(value)) return false
  if (/(url\s*\(|expression|javascript:|data:|@import|behavior|-moz-binding)/i.test(value)) return false
  return hexColorPattern.test(value) || namedColorPattern.test(value) || functionalColorPattern.test(value)
}

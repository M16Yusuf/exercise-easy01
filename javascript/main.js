

/**
 * String sortener
 * @param {string} inputs 
 * @returns {string}
 * menghapus character yang sama yang bersebelahan
 */
function StringShortener(inputs) {
  arrayInput = inputs.split("")
  ispossibleShort = true
  for (let i = 0; arrayInput.length >= i; i++) {
    if (arrayInput[i] == arrayInput[i + 1]) {
      arrayInput = arrayInput.toSpliced(i, 2)
    }
  }
  for (let i = 0; arrayInput.length >= i; i++) {
    if (arrayInput[i] == arrayInput[i + 1]) {
      arrayInput = arrayInput.toSpliced(i, 2)
    }
  }

  gabung = arrayInput.join("")
  if (arrayInput.length != 0) {
    return gabung
  } else {
    return "empty string"
  }
}

console.log("Jika aab =>", StringShortener("aab"))
console.log("Jika aaabba =>", StringShortener("aaabba"))
console.log("Jika aabb =>", StringShortener("aabb"))
console.log("Jika aaa =>", StringShortener("aaa"))
console.log("Jika aaabccddd =>", StringShortener("aaabccddd"))
function pickTest(start, end) {
    const array = [];

    for (let i = start; i <= end; i++ ) {
        array.push(i);
    }

    const testNumber = Math.floor(array.length / 4);

    for (let i = array.length - 1; i > 0; i--) {
        const j = Math.floor(Math.random()*(i+1));
        [array[i], array[j]] = [array[j], array[i]];
    }

    return array.slice(0, testNumber).sort((a, b) => a - b);
}

const start = 10;
const end = 27;

console.log(pickTest(start, end));
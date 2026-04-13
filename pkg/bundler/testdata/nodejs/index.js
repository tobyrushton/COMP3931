import { getRandomQuote } from './lib/lib.js'

export const lambda_handler = () => {
    console.log(getRandomQuote())
}
import { getRandomQuote } from './lib/lib.js'

export const quote_handler = () => {
    console.log(getRandomQuote())
}
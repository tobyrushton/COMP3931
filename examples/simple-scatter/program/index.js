import { http } from '@google-cloud/functions-framework'


http('FollowHandler', (req, res) => {
    const item = req.body['item']

    res.send({ item: item + 1 })
})
def handler(event, context):
   item = event.get('item')
   if item == None:
      return {"item": [1, 1, 1]}
   else:
      newVal = int(item) + 1
      return {"item": newVal}
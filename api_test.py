import requests
import json
import argparse

parser = argparse.ArgumentParser()
parser.add_argument("-u", "--user_id")
parser.add_argument("-t", "--token")
args = parser.parse_args()

max_items = 100

headers = {"Authorization": "Bearer " + args.token}
url = "https://graph.microsoft.com/v1.0/me/todo/lists/" + "AQMkADAwATY3ZmYAZS1jNzk1LWE1MDYtMDACLTAwCgAuAAADDk4oD9Cnukac1z0nu-lhqAEAsBrR7ADzpkyKMc-OkP7jggADMgM1iQAAAA==/tasks"
queryparameters = { '$top': max_items , '$skip': 0 } 

request = requests.get(url, headers=headers, params=queryparameters)
parsed = json.loads(request.text)

print(json.dumps(parsed, indent=4, sort_keys=True))
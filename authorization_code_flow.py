import requests
import json
import webbrowser
import argparse

parser = argparse.ArgumentParser()
parser.add_argument("-c", "--client_id")
parser.add_argument("-s", "--client_secret")
parser.add_argument("-t", "--tenant_id")
args = parser.parse_args()

authorize_url = "https://login.microsoftonline.com/" + args.tenant_id + "/oauth2/v2.0/authorize"
token_url = "https://login.microsoftonline.com/" + args.tenant_id + "/oauth2/v2.0/token"
headers = {"Content-Type":"application/json","X-Accept":"application/json"}
redirect_uri = "http://localhost"
scope = "offline_access Tasks.ReadWrite"

questparameter = {  'client_id': args.client_id, 
                    'response_type': 'code', 
                    'redirect_uri': redirect_uri, 
                    'response_mode': 'query', 
                    'scope': scope, 
                    'state': '12345'}

request = requests.post(authorize_url, headers=headers, params=questparameter)
print(request.url)

webbrowser.open(request.url)
code = input("code:")


headers = {"Content-Type":"application/x-www-form-urlencoded"}
payload = { 'grant_type': 'authorization_code',
            'client_id': args.client_id, 
            'code': code, 
            'redirect_uri': redirect_uri,
            'scope': scope, 
            'client_secret': args.client_secret}

data = {'grant_type': 'authorization_code', 'code': code, 'redirect_uri': redirect_uri}
access_token_response = requests.post(token_url, data=data, auth=(args.client_id, args.client_secret))
json_token = json.loads(access_token_response.text)

print(json.dumps(json_token, indent=4, sort_keys=True))
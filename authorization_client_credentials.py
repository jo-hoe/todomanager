import requests
import json
import webbrowser
import argparse

parser = argparse.ArgumentParser()
parser.add_argument("-c", "--client_id")
parser.add_argument("-s", "--client_secret")
parser.add_argument("-t", "--tenant_id")
args = parser.parse_args()

token_url = "https://login.microsoftonline.com/" + args.tenant_id + "/oauth2/v2.0/token"
headers = {"Content-Type":"application/x-www-form-urlencoded"}
scope = "https://graph.microsoft.com/.default"

data = {    'client_id': args.client_id, 
            'scope': scope, 
            'client_secret': args.client_secret,
            'grant_type': 'client_credentials'}

response = requests.post(token_url, headers=headers, data=data)
print(response.text)

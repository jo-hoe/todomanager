import requests
import json
import webbrowser
import argparse
import threading
from urllib.parse import urlparse
from http.server import BaseHTTPRequestHandler, HTTPServer

parser = argparse.ArgumentParser()
parser.add_argument("-c", "--client_id")
parser.add_argument("-cs", "--client_secret")
parser.add_argument("-t", "--tenant_id")
parser.add_argument("-s", "--scope")
args = parser.parse_args()

hostName = "localhost"
serverPort = 7861


class MyServer(BaseHTTPRequestHandler):
    def do_GET(self):
        query = urlparse(self.path).query
        if not query:
            self.send_response(200)
            self.send_header("Content-type", "application/json")
            self.end_headers()
            return

        query_components = dict(qc.split("=") for qc in query.split("&"))
        code = query_components["code"]
        data = {'grant_type': 'authorization_code',
                'code': code, 'redirect_uri': redirect_uri}
        access_token_response = requests.post(
            token_url, data=data, auth=(args.client_id, args.client_secret))
        json_token = json.loads(access_token_response.text)

        clientCredentials = "{\"clientId\": \"" + args.client_id + \
            "\", \"clientSecret\": \"" + args.client_secret+"\"}"

        result = str(json_token).replace("'", "\"") + ",\n" + clientCredentials

        self.send_response(200)
        self.send_header("Content-type", "application/json")
        self.end_headers()
        self.wfile.write(bytes(result, "utf-8"))


def spinUpServer():
    webServer = HTTPServer((hostName, serverPort), MyServer)
    webServer.serve_forever()


threading.Thread(target=spinUpServer).start()

authorize_url = "https://login.microsoftonline.com/" + \
    args.tenant_id + "/oauth2/v2.0/authorize"
token_url = "https://login.microsoftonline.com/" + \
    args.tenant_id + "/oauth2/v2.0/token"
headers = {"Content-Type": "application/json", "X-Accept": "application/json"}
redirect_uri = "http://" + hostName + ":" + str(serverPort)

questparameter = {'client_id': args.client_id,
                  'response_type': 'code',
                  'redirect_uri': redirect_uri,
                  'response_mode': 'query',
                  'scope':  args.scope}

request = requests.post(authorize_url, headers=headers, params=questparameter)
print(request.url)

webbrowser.open(request.url)

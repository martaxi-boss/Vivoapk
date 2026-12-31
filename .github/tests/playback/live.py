"""Only serves the synthetic channel on the runner's loopback interface."""
import http.server, re, sys, time
from pathlib import Path

root = Path(sys.argv[1]).resolve()
start = None

class Stream(http.server.BaseHTTPRequestHandler):
    def do_GET(self):
        global start
        if self.path=='/channel.m3u8':
            now = time.monotonic()
            if start is None:
                start = now
            seq = min(16, int((now-start)/2))
            text = '#EXTM3U\n#EXT-X-VERSION:3\n#EXT-X-TARGETDURATION:2\n'
            text += f'#EXT-X-MEDIA-SEQUENCE:{seq}\n'
            for i in range(seq, seq+6):
                text += f'#EXTINF:2.000,\npart{i}.ts\n'
            data, mime = text.encode('ascii'), 'application/vnd.apple.mpegurl'
            print('LIVE_SEQUENCE',seq,flush=True)
        elif re.fullmatch(r'/part(?:[0-9]|1[0-9]|2[01])\.ts',self.path):
            data, mime = (root/self.path[1:]).read_bytes(), 'video/mp2t'
        else:
            self.send_error(404)
            return
        self.send_response(200)
        self.send_header('Content-Type',mime)
        self.send_header('Content-Length',str(len(data)))
        self.send_header('Cache-Control','no-store')
        self.end_headers()
        self.wfile.write(data)

http.server.ThreadingHTTPServer(('127.0.0.1',28980),Stream).serve_forever()

"""One private HTTPS origin in a new, non-persistent Android CI emulator."""
import os
from pathlib import Path
import re
import subprocess as sp
import time
from xml.etree import ElementTree

serial = os.environ['ANDROID_SERIAL']
assert os.environ.get('GITHUB_ACTIONS') == 'true' and serial == 'emulator-5554'
assert os.environ['ANDROID_AVD_HOME'] == os.environ['RUNNER_TEMP'] + '/user/avd'


def adb(*args, check=True):
    return sp.run(['adb', '-s', serial, *map(str, args)], check=check, timeout=25,
                  stdout=sp.PIPE, stderr=sp.PIPE).stdout.decode(errors='replace')


def shell(*args):
    return adb('shell', *args).strip()


assert adb('emu', 'avd', 'name').splitlines()[0] == 'vivo'
assert shell('getprop', 'ro.kernel.qemu') == '1'
assert shell('getprop', 'ro.build.version.sdk') == '35'
assert Path(os.environ['ANDROID_AVD_HOME'], 'vivo.avd', 'config.ini').is_file()
os.umask(0o077)
tls = Path(os.environ['RUNNER_TEMP']) / 'loopback-tls'
tls.mkdir(mode=0o700)


def openssl(*args):
    sp.run(['openssl', *args], cwd=tls, check=True, stdout=sp.DEVNULL,
           stderr=sp.DEVNULL, timeout=20)


# Issue one short-lived leaf for 127.0.0.1. Destroy the issuer key before
# the first request. No certificate, private key or app data is exported.
openssl('req', '-new', '-x509', '-newkey', 'rsa:2048', '-nodes', '-days', '1',
        '-keyout', 'issuer.key', '-out', 'issuer.pem', '-subj', '/CN=VivoLoopback',
        '-addext', 'basicConstraints=critical,CA:TRUE,pathlen:0',
        '-addext', 'keyUsage=critical,keyCertSign,cRLSign')
openssl('req', '-new', '-newkey', 'rsa:2048', '-nodes', '-keyout', 'leaf.key',
        '-out', 'leaf.csr', '-subj', '/CN=127.0.0.1')
(tls / 'extensions').write_text('basicConstraints=critical,CA:FALSE\n'
    'subjectAltName=IP:127.0.0.1\nextendedKeyUsage=serverAuth\n'
    'keyUsage=critical,digitalSignature,keyEncipherment\n')
openssl('x509', '-req', '-in', 'leaf.csr', '-days', '1', '-CA', 'issuer.pem',
        '-CAkey', 'issuer.key', '-CAcreateserial', '-out', 'leaf.pem', '-extfile', 'extensions')
(tls / 'issuer.key').unlink()
openssl('verify', '-CAfile', 'issuer.pem', '-verify_ip', '127.0.0.1', 'leaf.pem')
openssl('x509', '-in', 'issuer.pem', '-outform', 'DER', '-out', 'VivoLoopback.crt')
adb('push', tls / 'VivoLoopback.crt', '/sdcard/Download/VivoLoopback.crt')

# Install just the public test issuer via the normal user Settings screens.
# Jellyfin 2.7.3 trusts user certificates. Keep TLS verification enabled.
packages = {'com.android.settings', 'com.android.certinstaller',
            'com.android.documentsui', 'com.google.android.documentsui', 'android'}


def screen():
    raw = adb('exec-out', 'uiautomator', 'dump', '--compressed', '/dev/tty', check=False)
    if '<?xml' not in raw or '</hierarchy>' not in raw:
        return []
    nodes = ElementTree.fromstring(raw[raw.index('<?xml'):raw.index('</hierarchy>') + 12])
    return [n for n in nodes.iter('node') if n.get('package') in packages and
            n.get('password') != 'true' and n.get('enabled') == 'true']


def label(node):
    return (node.get('text') or node.get('content-desc') or '').strip().lower()


def choose(step, options, scroll=False):
    for attempt in range(10):
        nodes = screen()
        for node in nodes:
            if label(node) not in options:
                continue
            bounds = re.findall(r'\d+', node.get('bounds', ''))
            if len(bounds) == 4:
                left, top, right, bottom = map(int, bounds)
                if right - left > 4 and bottom - top > 8:
                    shell('input', 'tap', (left + right) // 2, (top + bottom) // 2)
                    print('LOCAL_TLS_SETTINGS=' + step, flush=True)
                    time.sleep(.65)
                    return
        if scroll and nodes and attempt % 2:
            shell('input', 'swipe', '535', '1450', '535', '510', '510')
        time.sleep(.45)
    safe = sorted({n.get('resource-id', '').split('/')[-1] for n in nodes if n.get('resource-id')})
    print('LOCAL_TLS_SETTINGS_MISSING', step, safe[:25], flush=True)
    raise RuntimeError('missing loopback certificate step ' + step)


shell('am', 'start', '-W', '-a', 'com.android.settings.MORE_SECURITY_PRIVACY_SETTINGS')
choose('credentials', {'encryption & credentials', 'encryption and credentials'}, True)
choose('install', {'install a certificate', 'install from storage'}, True)
choose('ca', {'ca certificate'})
choose('confirm', {'install anyway'})
choose('fixture', {'vivoloopback.crt', 'vivoloopback'})
time.sleep(1)
nodes = screen()
if any(n.get('package') == 'com.android.certinstaller' and label(n) == 'ok' for n in nodes):
    choose('certificate-name', {'ok'})
shell('input', 'keyevent', 'KEYCODE_HOME')
print('LOCAL_TLS_FIXTURE_READY', flush=True)

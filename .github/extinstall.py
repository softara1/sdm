# Builds a CRX3 of a folder with a fresh key; prints the extension ID. Test only.
import sys, os, zipfile, struct, hashlib, io
from cryptography.hazmat.primitives.asymmetric import rsa, padding
from cryptography.hazmat.primitives import hashes, serialization
src, out = sys.argv[1], sys.argv[2]
key = rsa.generate_private_key(public_exponent=65537, key_size=2048)
pub = key.public_key().public_bytes(serialization.Encoding.DER, serialization.PublicFormat.SubjectPublicKeyInfo)
crx_id = hashlib.sha256(pub).digest()[:16]
buf = io.BytesIO()
with zipfile.ZipFile(buf, 'w', zipfile.ZIP_DEFLATED) as z:
    for r, _, fs in os.walk(src):
        for f in fs:
            p = os.path.join(r, f); z.write(p, os.path.relpath(p, src).replace('\\', '/'))
zipb = buf.getvalue()
def varint(n):
    b = b''
    while True:
        c = n & 0x7f; n >>= 7
        if n: b += bytes([c | 0x80])
        else: return b + bytes([c])
def field(num, data): return varint(num << 3 | 2) + varint(len(data)) + data
signed = field(1, crx_id)
sig = key.sign(b'CRX3 SignedData\x00' + struct.pack('<I', len(signed)) + signed + zipb, padding.PKCS1v15(), hashes.SHA256())
proof = field(1, pub) + field(2, sig)
header = field(2, proof) + field(10000, signed)
open(out, 'wb').write(b'Cr24' + struct.pack('<II', 3, len(header)) + header + zipb)
print(''.join(chr(ord('a') + (b >> 4)) + chr(ord('a') + (b & 15)) for b in crx_id))

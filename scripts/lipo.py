#!/usr/bin/env python3
"""Assemble plusieurs exécutables Mach-O « minces » (une architecture chacun) en un exécutable universel (« fat »),
comme `lipo -create` (outil Apple absent sous Linux). Usage : lipo.py <sortie> <mach-o 1> <mach-o 2> …

Format : en-tête big-endian FAT_MAGIC (0xcafebabe), nombre d'architectures, puis pour chacune
(cputype, cpusubtype, offset, taille, alignement en puissance de 2) ; chaque tranche est recopiée telle quelle
(la signature ad hoc de la tranche arm64 reste valable). Comme lipo : tranches triées par cputype, alignées sur la
page de leur architecture (2^14 octets pour arm64, 2^12 pour x86_64) — sortie identique octet pour octet à llvm-lipo."""
import os
import struct
import sys

MH_MAGIC_64 = 0xFEEDFACF
CPU_ARM64 = 0x0100000C


def main(out, srcs):
    slices = []
    for p in srcs:
        b = open(p, 'rb').read()
        magic, cpu, sub = struct.unpack('<Iii', b[:12])
        if magic != MH_MAGIC_64:
            sys.exit(f'{p} : pas un Mach-O 64 bits')
        slices.append((cpu, sub, b))
    if len({s[0] for s in slices}) != len(slices):
        sys.exit('architectures en double')
    slices.sort(key=lambda s: s[0])
    head = 8 + 20 * len(slices)
    off, table, body = head, [], []
    for cpu, sub, b in slices:
        al = 14 if cpu == CPU_ARM64 else 12
        off = (off + (1 << al) - 1) & ~((1 << al) - 1)
        table.append(struct.pack('>iiIII', cpu, sub, off, len(b), al))
        body.append((off, b))
        off += len(b)
    with open(out, 'wb') as f:
        f.write(struct.pack('>II', 0xCAFEBABE, len(slices)) + b''.join(table))
        for o, b in body:
            f.write(b'\0' * (o - f.tell()))
            f.write(b)
    os.chmod(out, 0o755)


if __name__ == '__main__':
    if len(sys.argv) < 4:
        sys.exit(__doc__)
    main(sys.argv[1], sys.argv[2:])

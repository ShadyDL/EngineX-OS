#!/bin/sh
# Bouwt libenginex-framecap.so voor armhf (SC LIVE 4 en de andere 32-bit spelers).
# Draai in de container enginex-armhf (zie docs/FORK-BUILD.md), vanuit de root van de repo.
set -eu
out=${OUT:-out/fork/framecap}
mkdir -p "$out"
arm-linux-gnueabihf-gcc -O2 -Wall -Wextra -Werror -shared -fPIC -o "$out/libenginex-framecap.so" \
    tools/framecap/framecap.c -ldl
# Geen symbool nieuwer dan glibc 2.39, de versie op de SC LIVE 4 met Engine OS 5.4.0.
newest=$(arm-linux-gnueabihf-objdump -T "$out/libenginex-framecap.so" | grep -oE 'GLIBC_2\.[0-9]+' | sort -t. -k2 -n -u | tail -n 1)
echo "nieuwste glibc-symbool: $newest"
[ "${newest#GLIBC_2.}" -le 39 ]

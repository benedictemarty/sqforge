# SPDX-License-Identifier: EUPL-1.2
# make : sqforge, un seul exécutable | make cmoc : compilateur C | make tests | make atelier | make exemples | make clean
# make machine : refait web/coeur.js et web/coeur.wasm depuis Phosquale (Emscripten)
# make executables : Linux, Windows et macOS, dans build/executables | make editeur : refait web/codemirror.js (npm)
CC ?= cc
GO := CGO_ENABLED=0 go build -trimpath -ldflags="-s -w"
CIBLES := linux-amd64 linux-arm64 windows-amd64 darwin-amd64 darwin-arm64
LWVER := 4.26
LWSUM := 1eed7a8ab9e82403badf351c1ac7de9d26aaae126f7acac9ecde906fd6636bff
CMVER := 0.1.103
CMSUM := d55f1eb6807eaeb6e163ed441fec60eca0bd60148e472e7b5b9fe4332cb040ab
C := $(CURDIR)/build/cmoc

.PHONY: all executables $(CIBLES) editeur machine cmoc tests atelier exemples clean
.DELETE_ON_ERROR:
all:
	$(GO) -o sqforge ./cmd/sqforge
executables: $(CIBLES)
$(CIBLES):
	@mkdir -p build/executables
	GOOS=$(word 1,$(subst -, ,$@)) GOARCH=$(word 2,$(subst -, ,$@)) $(GO) -o build/executables/sqforge-$@$(if $(findstring windows,$@),.exe) ./cmd/sqforge

# compilateur C : lwtools puis CMOC (GPL-3.0), téléchargés, vérifiés et compilés dans build/ ; il faut curl, g++, flex et bison
cmoc: $(C)/bin/cmoc
$(C)/bin/cmoc:
	@for t in curl flex bison c++ cpp; do command -v $$t >/dev/null || { echo "il manque $$t"; exit 1; }; done
	mkdir -p build/src $(C)/bin
	curl -fsSL -o build/src/lwtools.tgz http://www.lwtools.ca/releases/lwtools/lwtools-$(LWVER).tar.gz
	curl -fsSL -o build/src/cmoc.tgz http://sarrazip.com/dev/cmoc-$(CMVER).tar.gz
	printf '%s  %s\n' $(LWSUM) build/src/lwtools.tgz $(CMSUM) build/src/cmoc.tgz | sha256sum -c
	cd build/src && rm -rf lwtools-$(LWVER) cmoc-$(CMVER) && tar xzf lwtools.tgz && tar xzf cmoc.tgz
	$(MAKE) -j4 -C build/src/lwtools-$(LWVER) > build/src/lwtools.log 2>&1 || { tail -20 build/src/lwtools.log; exit 1; }
	cd build/src/lwtools-$(LWVER) && cp lwasm/lwasm lwlink/lwlink lwlink/lwobjdump lwar/lwar $(C)/bin/
	cd build/src/cmoc-$(CMVER) && export PATH="$(C)/bin:$$PATH" && { ./configure --prefix=$(C) && $(MAKE) -j4 && $(MAKE) install; } > ../cmoc.log 2>&1 || { tail -20 ../cmoc.log; exit 1; }

# éditeur de code : web/codemirror.js est dans le dépôt ; à refaire seulement pour changer de version
editeur:
	mkdir -p build/editeur && cp outils/editeur/* build/editeur/
	cd build/editeur && npm ci --no-audit --no-fund && npx esbuild entree.js --bundle --minify --format=iife --global-name=CM --legal-comments=none --outfile=../../web/codemirror.js
	{ echo "web/codemirror.js contient CodeMirror 6 et Lezer, https://codemirror.net, sous la licence suivante."; echo; cat build/editeur/node_modules/@codemirror/state/LICENSE; } > web/codemirror.LICENCE.txt

tests: all build/pilote
	sh tests/lance.sh
atelier: all
	./sqforge atelier
exemples: all
	for e in exemples/*/; do ./sqforge construire $$e || exit 1; done
clean:
	rm -f sqforge build/executables/sqforge-*
	rm -rf exemples/*/build

# essais : le cœur de Phosquale, compilé ici ; rien n'est écrit chez lui
PHOSQUALE ?= ../Phosquale
# tous les en-têtes de Phosquale : une retouche d'un en-tête reconstruit les objets (sinon squale_t se décale et le pilote segfault)
PHEADERS := $(shell find $(PHOSQUALE)/include $(PHOSQUALE)/src -name '*.h' 2>/dev/null)
COEUR := $(shell sed -n 's/^CORE := //p' $(PHOSQUALE)/Makefile 2>/dev/null)
COEURO := $(COEUR:%.c=build/phosquale/%.o)
build/phosquale/%.o: $(PHOSQUALE)/%.c $(PHEADERS)
	@mkdir -p $(@D)
	$(CC) -O2 -std=c11 -D_GNU_SOURCE -w -I$(PHOSQUALE)/include -I$(PHOSQUALE)/src/io/nano -c -o $@ $<
build/pilote: tests/pilote.c $(COEURO) $(PHEADERS)
	$(CC) -O2 -std=c11 -D_GNU_SOURCE -w -I$(PHOSQUALE)/include -I$(PHOSQUALE)/src/io/nano -o $@ tests/pilote.c $(COEURO) -lm -lpthread

# machine de l'atelier : web/coeur.js et web/coeur.wasm sont dans le dépôt ; à refaire pour suivre Phosquale, depuis une version validée
EMCC ?= $(or $(shell command -v emcc),$(HOME)/emsdk/upstream/emscripten/emcc)
machine:
	$(MAKE) -C $(PHOSQUALE) build/moniteur.c build/charset.c
	$(EMCC) -O2 -std=c11 -D_GNU_SOURCE -I$(PHOSQUALE)/include -I$(PHOSQUALE)/src/io/nano -Wall -Wextra -o web/coeur.js outils/machine/machine.c $(addprefix $(PHOSQUALE)/,$(COEUR)) -lm -sMODULARIZE -sEXPORT_NAME=Coeur -sENVIRONMENT=web \
	  -sALLOW_MEMORY_GROWTH -sDYNAMIC_EXECUTION=0 -sFORCE_FILESYSTEM -sEXPORTED_RUNTIME_METHODS=ccall,FS,HEAPU8,HEAP16,UTF8ToString

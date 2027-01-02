/* SPDX-License-Identifier: EUPL-1.2 */
/* Extension VS Code minimale : lance « sqforge lsp » et le branche comme serveur de langage.
   Aucune logique métier ici — propositions, survol, fautes, définition, usages et renommage
   viennent tous du serveur (voir docs/adr/0006-editeur-ouvert.md). */
'use strict';
const { workspace } = require('vscode');
const { LanguageClient, TransportKind } = require('vscode-languageclient/node');

let client;

function activate(context) {
  const chemin = workspace.getConfiguration('sqforge').get('chemin') || 'sqforge';
  const serveur = { command: chemin, args: ['lsp'], transport: TransportKind.stdio };
  const client0 = {
    /* tous les fichiers source d'un projet ; le serveur ignore ceux hors d'un projet sqforge */
    documentSelector: [{ scheme: 'file', pattern: '**/*.{asm,inc,c,h,bas}' }],
  };
  client = new LanguageClient('sqforge', 'SqForge', serveur, client0);
  client.start();
  context.subscriptions.push(client);
}

function deactivate() {
  return client ? client.stop() : undefined;
}

module.exports = { activate, deactivate };

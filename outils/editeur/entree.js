/* SPDX-License-Identifier: EUPL-1.2 */
/* Ce que l'atelier prend dans CodeMirror ; « make editeur » en fait web/codemirror.js, gardé dans le dépôt. */
export { EditorState, EditorSelection, Compartment, StateEffect, StateField, RangeSet } from '@codemirror/state';
export { EditorView, keymap, lineNumbers, highlightActiveLine, highlightActiveLineGutter, highlightSpecialChars, drawSelection, dropCursor, rectangularSelection, crosshairCursor, hoverTooltip, gutter, GutterMarker, Decoration } from '@codemirror/view';
export { defaultKeymap, history, historyKeymap, toggleComment, insertNewline, indentLess, indentMore } from '@codemirror/commands';
export { search, searchKeymap, openSearchPanel, highlightSelectionMatches } from '@codemirror/search';
export { autocompletion, closeBrackets, closeBracketsKeymap, completionKeymap, completeAnyWord, snippetCompletion, acceptCompletion, startCompletion, completionStatus, currentCompletions } from '@codemirror/autocomplete';
export { linter, lintGutter, lintKeymap, forceLinting, forEachDiagnostic } from '@codemirror/lint';
export { StreamLanguage, HighlightStyle, syntaxHighlighting, bracketMatching, foldGutter, foldKeymap, indentOnInput, indentUnit, syntaxTree } from '@codemirror/language';
export { cpp } from '@codemirror/lang-cpp';
export { tags } from '@lezer/highlight';

import test from 'node:test';
import assert from 'node:assert/strict';

import {
	createEmptyTable,
	updateCellInRows,
	getSaveFileInfo,
	isLineEndingDisabled,
	saveContentToBrowser,
	copyTextToClipboard,
	validateTableRows,
	copyTableToMemory,
	pasteTableFromMemory,
	canCopyTable,
	canPasteTable,
	resolveDefaultManualLang,
	getManualMeta
} from '../../web/js/editor-logic.js';
import {
	parseData,
	serializeData,
	applyTableOperation
} from '../../web/js/wasm-client.js';

test('createEmptyTable creates specified dimensions filled with empty strings', () => {
	const rows = createEmptyTable(2, 3);
	assert.deepEqual(rows, [
		['', '', ''],
		['', '', '']
	]);
});

test('createEmptyTable validates bounds (1..50)', () => {
	assert.throws(() => createEmptyTable(0, 3), /1〜50/);
	assert.throws(() => createEmptyTable(51, 3), /1〜50/);
	assert.throws(() => createEmptyTable(3, 0), /1〜50/);
	assert.throws(() => createEmptyTable(3, 51), /1〜50/);
});

test('updateCellInRows returns a new 2D array without mutating original', () => {
	const original = [
		['a', 'b'],
		['c', 'd']
	];
	const updated = updateCellInRows(original, 1, 0, 'X');
	assert.deepEqual(updated, [
		['a', 'b'],
		['X', 'd']
	]);
	assert.deepEqual(original, [
		['a', 'b'],
		['c', 'd']
	]);
});

test('getSaveFileInfo returns expected fileName and extension', () => {
	assert.deepEqual(getSaveFileInfo('CSV'), { ext: 'csv', fileName: 'web-data-editor.csv' });
	assert.deepEqual(getSaveFileInfo('TSV'), { ext: 'tsv', fileName: 'web-data-editor.tsv' });
	assert.deepEqual(getSaveFileInfo('JSON'), { ext: 'json', fileName: 'web-data-editor.json' });
	assert.deepEqual(getSaveFileInfo('Markdown'), { ext: 'md', fileName: 'web-data-editor.md' });
});

test('isLineEndingDisabled is true for JSON and Markdown', () => {
	assert.equal(isLineEndingDisabled('JSON'), true);
	assert.equal(isLineEndingDisabled('Markdown'), true);
	assert.equal(isLineEndingDisabled('CSV'), false);
	assert.equal(isLineEndingDisabled('TSV'), false);
});

test('saveContentToBrowser uses showSaveFilePicker when available', async () => {
	let writtenContent = null;
	let closed = false;
	let pickerOpts = null;

	const env = {
		showSaveFilePicker: async (opts) => {
			pickerOpts = opts;
			return {
				createWritable: async () => ({
					write: async (c) => {
						writtenContent = c;
					},
					close: async () => {
						closed = true;
					}
				})
			};
		}
	};

	const result = await saveContentToBrowser('a,b\n1,2', 'web-data-editor.csv', env);
	assert.equal(result, 'picker');
	assert.equal(pickerOpts.suggestedName, 'web-data-editor.csv');
	assert.equal(writtenContent, 'a,b\n1,2');
	assert.equal(closed, true);
});

test('saveContentToBrowser falls back to Blob anchor download when showSaveFilePicker is unavailable', async () => {
	let clicked = false;
	let removed = false;
	let revokedUrl = null;
	const createdAnchor = {
		href: '',
		download: '',
		click: () => {
			clicked = true;
		},
		remove: () => {
			removed = true;
		}
	};

	const env = {
		createBlob: (parts, options) => ({ parts, options }),
		createObjectURL: () => 'blob:mock-url',
		revokeObjectURL: (url) => {
			revokedUrl = url;
		},
		createAnchor: () => createdAnchor,
		appendAnchor: () => {}
	};

	const result = await saveContentToBrowser('a\tb', 'web-data-editor.tsv', env);
	assert.equal(result, 'blob');
	assert.equal(createdAnchor.href, 'blob:mock-url');
	assert.equal(createdAnchor.download, 'web-data-editor.tsv');
	assert.equal(clicked, true);
	assert.equal(removed, true);
	assert.equal(revokedUrl, 'blob:mock-url');
});

test('copyTextToClipboard writes text via clipboard API', async () => {
	let copied = '';
	await copyTextToClipboard('| a | b |', {
		writeText: async (text) => {
			copied = text;
		}
	});
	assert.equal(copied, '| a | b |');
});

test('wasm-client wrappers unwrap JSON envelope and throw on error', () => {
	const mockApi = {
		parseData: (content, fmt, lf) => {
			if (content === 'bad') {
				return JSON.stringify({ success: false, error: 'parse failed' });
			}
			return JSON.stringify({ success: true, data: [['h1', 'h2']] });
		},
		serializeData: () => JSON.stringify({ success: true, content: 'h1,h2' }),
		applyTableOperation: () => JSON.stringify({ success: true, data: [['h1', 'h2'], ['', '']] })
	};

	assert.deepEqual(parseData(mockApi, 'h1,h2', 'CSV', 'LF'), [['h1', 'h2']]);
	assert.throws(() => parseData(mockApi, 'bad', 'CSV', 'LF'), /parse failed/);
	assert.equal(serializeData(mockApi, [['h1', 'h2']], 'CSV', 'LF'), 'h1,h2');
	assert.deepEqual(applyTableOperation(mockApi, [['h1', 'h2']], 'insertRow', { index: 0, position: 'after' }), [
		['h1', 'h2'],
		['', '']
	]);
});

test('copyTableToMemory returns a deep copy without mutating original', () => {
	const original = [
		['h1', 'h2'],
		['a', 'b']
	];
	const copied = copyTableToMemory(original);
	assert.deepEqual(copied, original);
	assert.notEqual(copied, original);
	assert.notEqual(copied[0], original[0]);

	original[1][0] = 'modified';
	assert.deepEqual(copied, [
		['h1', 'h2'],
		['a', 'b']
	]);
});

test('pasteTableFromMemory returns a deep copy and preserves memory for repeated paste', () => {
	const memory = [
		['h1', 'h2'],
		['v1', 'v2']
	];
	const firstPaste = pasteTableFromMemory(memory);
	firstPaste[0][0] = 'changed';
	const secondPaste = pasteTableFromMemory(memory);

	assert.deepEqual(secondPaste, [
		['h1', 'h2'],
		['v1', 'v2']
	]);
	assert.notEqual(secondPaste, memory);
	assert.notEqual(secondPaste[0], memory[0]);
});

test('copyTableToMemory and pasteTableFromMemory reject empty or invalid table data', () => {
	assert.throws(() => copyTableToMemory([]), /表データ/);
	assert.throws(() => copyTableToMemory(null), /表データ/);
	assert.throws(() => copyTableToMemory([['a', 'b'], ['c']]), /列数/);
	assert.throws(() => copyTableToMemory([['a', 1]]), /文字列/);
	assert.throws(() => validateTableRows([[]]), /形式/);

	assert.throws(() => pasteTableFromMemory(null), /ペースト/);
	assert.throws(() => pasteTableFromMemory([]), /ペースト/);
	assert.throws(() => pasteTableFromMemory([['a'], ['b', 'c']]), /列数/);
	assert.throws(() => pasteTableFromMemory([[null]]), /文字列/);
});

test('canCopyTable and canPasteTable reflect non-empty array state', () => {
	assert.equal(canCopyTable([]), false);
	assert.equal(canCopyTable(null), false);
	assert.equal(canCopyTable([['a']]), true);

	assert.equal(canPasteTable(null), false);
	assert.equal(canPasteTable([]), false);
	assert.equal(canPasteTable([['a']]), true);
});

test('resolveDefaultManualLang returns ja for ja* locales and en otherwise', () => {
	assert.equal(resolveDefaultManualLang('ja'), 'ja');
	assert.equal(resolveDefaultManualLang('ja-JP'), 'ja');
	assert.equal(resolveDefaultManualLang('JA'), 'ja');
	assert.equal(resolveDefaultManualLang('en-US'), 'en');
	assert.equal(resolveDefaultManualLang('fr'), 'en');
	assert.equal(resolveDefaultManualLang(''), 'en');
	assert.equal(resolveDefaultManualLang(undefined), 'en');
	assert.equal(resolveDefaultManualLang(null), 'en');
});

test('getManualMeta returns allowlisted src and title with fallback to en', () => {
	assert.deepEqual(getManualMeta('ja'), {
		lang: 'ja',
		label: '日本語',
		src: './manual.ja.html',
		title: 'Web Data Editor マニュアル'
	});
	assert.deepEqual(getManualMeta('en'), {
		lang: 'en',
		label: 'English',
		src: './manual.en.html',
		title: 'Web Data Editor Manual'
	});
	assert.deepEqual(getManualMeta('../evil'), {
		lang: 'en',
		label: 'English',
		src: './manual.en.html',
		title: 'Web Data Editor Manual'
	});
});

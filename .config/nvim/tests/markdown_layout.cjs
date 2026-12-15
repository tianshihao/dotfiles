// Run with node tests/markdown_layout.cjs. Exercise the JS sent to VS Code.
const assert = require("node:assert/strict");
const fs = require("node:fs");
const path = require("node:path");
const source = fs.readFileSync(path.join(__dirname, "../lua/config/markdown_vscode.lua"), "utf8");
const decorate = new Function("vscode", "args", source.match(/local decorate = \[\[([\s\S]*?)\]\]/)[1]);

let split, change, edit;
const uri = "file:///example.md";
const text = "## " + "长标题 😀 ".repeat(25);
const end = { line: 0, character: text.length };
const document = { uri, lineCount: 8, lineAt: line => ({ text, range: { end: line ? {...end, line} : end } }) };
function editor() {
  return {
    document, visibleRanges: [], applied: new Map(), writes: 0,
    setDecorations(type, ranges) {
      this.writes++;
      if (ranges.length) this.applied.set(type, ranges);
      else this.applied.delete(type);
      if (type.after) this.labels = ranges;
    },
  };
}
const first = editor(), second = editor();
const config = { wordWrap: "wordWrapColumn", wordWrapColumn: 73 };
const vscode = {
  Range: class {
    constructor(a,b,c,d) {
      this.start = c === undefined ? a : { line: a, character: b };
      this.end = c === undefined ? b : { line: c, character: d };
    }
  },
  DecorationRangeBehavior: { ClosedClosed: 1 },
  window: {
    visibleTextEditors: [first],
    createTextEditorDecorationType: options => ({...options, dispose() { this.disposed = true; }}),
    onDidChangeTextEditorVisibleRanges() {},
    onDidChangeVisibleTextEditors(callback) { split = callback; return {}; },
  },
  workspace: {
    onDidChangeTextDocument(callback) { edit = callback; return {}; },
    onDidChangeConfiguration(callback) { change = callback; },
    getConfiguration(section, scope) {
      assert.equal(section, "editor");
      assert.equal(scope, document);
      return { get: (key, fallback) => config[key] ?? fallback };
    },
  },
};
const groups = [
  {style: {isWholeLine:true, backgroundColor:"#24435c",borderWidth:"0 0 2px 0"}, ranges:[[0,0,0,0]]},
  {style: {isWholeLine:true, backgroundColor:"#382f50"}, ranges:[[1,0,1,0]]},
  {style: {isWholeLine:true, backgroundColor:"#102b3e"}, ranges:[[2,0,2,0]]},
  {style: {isWholeLine:true, backgroundColor:"#16252f"}, ranges:[[3,0,3,0]]},
  {style: {isWholeLine:true, borderStyle:"solid",borderWidth:"0 0 1px 0"}, ranges:[[4,0,4,0]]},
  {style: {backgroundColor:"#17364a"}, ranges:[[5,3,5,12]]},
];
const payload = { uri, groups, tables: [], inserts: [], hidden: [], labels: [[0, { contentText: "§ 1" }]] };
decorate(vscode, payload);
vscode.window.visibleTextEditors.push(second);
split(vscode.window.visibleTextEditors);
for (const [mode, column, spacing] of [["wordWrapColumn", 73, 0], ["bounded", 104, 1.5], ["on", 56, 0], ["off", 95, 0]]) {
  Object.assign(config, { wordWrap: mode, wordWrapColumn: column, letterSpacing: spacing });
  change({ affectsConfiguration: (key, scope) => key === "editor.wordWrapColumn" && scope === document });
  for (const ed of [first, second]) {
    assert.equal(ed.labels.length, 1);
    const [{ range, renderOptions: { after } }] = ed.labels;
    assert.equal(range.start, end);
    assert.equal(range.end, end);
    assert.match(after.width, /100cqw/);
    assert.equal(after.width.includes(column + "ch"), ["bounded", "wordWrapColumn"].includes(mode));
    assert.match(after.textDecoration, /position:absolute/);
    const bands = [...ed.applied.keys()].filter(t => t.border);
    assert.equal(bands.length, 5, "Expected H1, H2, code, quote and horizontal rule");
    assert.ok(bands.some(t => t.borderWidth === "0 0 1px 0" && t.borderStyle === "solid"));
    assert.ok(bands.some(t => t.borderWidth === "0 0 2px 0"));
    for (const band of bands) {
      assert.ok(band.isWholeLine && !band.disposed);
      const edge = band.border.match(/max-width:calc\((.+)\); /)[1];
      assert.ok(after.width.includes(edge), "Markdown band and label use different wrap metrics");
      if (spacing) assert.ok(edge.includes(column * spacing + "px"));
    }
    assert.ok([...ed.applied.keys()].some(t => t.backgroundColor === "#17364a" && !t.border));
  }
}
const counts = [first.writes, second.writes];
for (const letter of "abc中文") {
  edit({document, contentChanges:[{range:{isSingleLine:true, start:{line:6}},text:letter}]});
  decorate(vscode, {...payload,editing:6});
}
assert.deepEqual([first.writes,second.writes],counts,"Unrelated decorations reset while typing");
edit({document,contentChanges:[{range:{isSingleLine:true,start:{line:2}},text:"x"}]});
decorate(vscode, payload);
assert.equal(first.writes, counts[0]+1, "Edited row should refresh only its own group");
decorate(vscode, { ...payload, editing: 0 });
assert.deepEqual(first.labels, []);
assert.deepEqual(second.labels, []);
decorate(vscode, { ...payload, base: { backgroundColor: "#f5f5f5" } });
for (const ed of [first, second]) {
  const base = [...ed.applied.keys()].find(t => t.backgroundColor === "#f5f5f5");
  assert.ok(base.isWholeLine && !base.border, "Document canvas must stay full width");
}
console.log("PASS Markdown wrap, split editors and stable decorations while typing");

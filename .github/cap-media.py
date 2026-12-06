import sys, os, zipfile, struct, zlib, subprocess, random
d = sys.argv[1]; os.makedirs(d, exist_ok=True)
random.seed(7)
def w(n, b): open(os.path.join(d, n), 'wb').write(b)
# --- PDF: several real pages of text (valid xref) ---
def pdf(pages):
    objs = []; 
    objs.append(b"<< /Type /Catalog /Pages 2 0 R >>")
    kids = " ".join(f"{3+2*i} 0 R" for i in range(len(pages)))
    objs.append(f"<< /Type /Pages /Kids [{kids}] /Count {len(pages)} >>".encode())
    for i, lines in enumerate(pages):
        objs.append(f"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 595 842] /Contents {4+2*i} 0 R /Resources << /Font << /F1 {3+2*len(pages)} 0 R >> >> >>".encode())
        txt = "BT /F1 22 Tf 60 780 Td (" + lines[0] + ") Tj ET\n"
        y = 740
        for l in lines[1:]:
            txt += f"BT /F1 12 Tf 60 {y} Td ({l}) Tj ET\n"; y -= 20
        txt = txt.encode(); objs.append(b"<< /Length %d >>\nstream\n" % len(txt) + txt + b"endstream")
    objs.append(b"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>")
    out = b"%PDF-1.4\n"; offs = []
    for i, o in enumerate(objs):
        offs.append(len(out)); out += f"{i+1} 0 obj\n".encode() + o + b"\nendobj\n"
    x = len(out); out += f"xref\n0 {len(objs)+1}\n0000000000 65535 f \n".encode()
    for o in offs: out += f"{o:010d} 00000 n \n".encode()
    out += f"trailer\n<< /Size {len(objs)+1} /Root 1 0 R >>\nstartxref\n{x}\n%%EOF\n".encode()
    return out
pages = [[f"Sample Report - Page {p+1}"] + [f"Line {k+1}: this is a public sample document used to demonstrate downloading a PDF file." for k in range(30)] for p in range(8)]
w("report-sample.pdf", pdf(pages))
# --- DOCX ---
def docx():
    body = "".join(f'<w:p><w:r><w:t>Sample document paragraph {i+1}. This file is a harmless sample for the demo.</w:t></w:r></w:p>' for i in range(40))
    z = zipfile.ZipFile(os.path.join(d, "slides-sample.docx"), "w", zipfile.ZIP_DEFLATED)
    z.writestr("[Content_Types].xml", '<?xml version="1.0" encoding="UTF-8"?><Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"><Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Default Extension="xml" ContentType="application/xml"/><Override PartName="/word/document.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml"/></Types>')
    z.writestr("_rels/.rels", '<?xml version="1.0" encoding="UTF-8"?><Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="word/document.xml"/></Relationships>')
    z.writestr("word/document.xml", f'<?xml version="1.0" encoding="UTF-8"?><w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"><w:body>{body}</w:body></w:document>')
    z.close()
docx()
def xlsx():
    rows = "".join(f'<row r="{r}"><c r="A{r}" t="inlineStr"><is><t>Item {r}</t></is></c><c r="B{r}"><v>{r*7}</v></c><c r="C{r}"><v>{r*3.5}</v></c></row>' for r in range(1,60))
    z = zipfile.ZipFile(os.path.join(d, "sheet-sample.xlsx"), "w", zipfile.ZIP_DEFLATED)
    z.writestr("[Content_Types].xml", '<?xml version="1.0" encoding="UTF-8"?><Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"><Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Default Extension="xml" ContentType="application/xml"/><Override PartName="/xl/workbook.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"/><Override PartName="/xl/worksheets/sheet1.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/></Types>')
    z.writestr("_rels/.rels", '<?xml version="1.0" encoding="UTF-8"?><Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="xl/workbook.xml"/></Relationships>')
    z.writestr("xl/workbook.xml", '<?xml version="1.0" encoding="UTF-8"?><workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><sheets><sheet name="Sheet1" sheetId="1" r:id="rId1"/></sheets></workbook>')
    z.writestr("xl/_rels/workbook.xml.rels", '<?xml version="1.0" encoding="UTF-8"?><Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet1.xml"/></Relationships>')
    z.writestr("xl/worksheets/sheet1.xml", f'<?xml version="1.0" encoding="UTF-8"?><worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetData>{rows}</sheetData></worksheet>')
    z.close()
xlsx()
# --- zip: the real docs inside ---
z = zipfile.ZipFile(os.path.join(d, "archive-sample.zip"), "w", zipfile.ZIP_DEFLATED)
for n in ("report-sample.pdf", "slides-sample.docx", "sheet-sample.xlsx"): z.write(os.path.join(d, n), n)
z.writestr("readme.txt", "Sample archive for the SDM demo.\n" * 50)
z.close()

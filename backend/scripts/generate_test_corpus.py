import os
from reportlab.lib.pagesizes import letter
from reportlab.pdfgen import canvas
from reportlab.platypus import SimpleDocTemplate, Paragraph, Spacer, Table, TableStyle
from reportlab.lib.styles import getSampleStyleSheet
from reportlab.lib import colors

# Define the root directory for test documents
BASE_DIR = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "test_documents")

CATEGORIES = [
    "books", "research_papers", "textbooks", "manuals", "resumes", 
    "medical", "bank_statements", "legal", "government", "tables", 
    "scanned", "ocr", "multilingual", "corrupted", "encrypted", 
    "epub", "docx", "markdown", "html", "nightmares"
]

def create_directories():
    if not os.path.exists(BASE_DIR):
        os.makedirs(BASE_DIR)
    for category in CATEGORIES:
        os.makedirs(os.path.join(BASE_DIR, category), exist_ok=True)
    print(f"✅ Created directory structure at {BASE_DIR}")

def generate_standard_book(path):
    c = canvas.Canvas(path, pagesize=letter)
    
    # Page 1: Chapter Header and text
    c.setFont("Helvetica-Bold", 16)
    c.drawString(72, 700, "1. Introduction")
    
    c.setFont("Helvetica", 12)
    c.drawString(72, 670, "The Roman Empire expanded rapidly across Europe and the")
    c.drawString(72, 650, "Mediterranean. This expansion brought about unprecedented")
    c.drawString(72, 630, "economic growth, but also severe administrative chal-") # Hyphenated
    c.drawString(72, 610, "lenges.")
    
    # Footer
    c.drawString(300, 50, "Page 1")
    c.showPage()
    
    # Page 2: Text with Footer
    c.setFont("Helvetica", 12)
    c.drawString(72, 700, "As the empire grew, so did the complexity of managing")
    c.drawString(72, 680, "its vast territories. Taxation became a central issue.")
    
    # Footer
    c.drawString(300, 50, "Page 2")
    c.save()
    print(f"📄 Generated {path}")

def generate_table_heavy_doc(path):
    doc = SimpleDocTemplate(path, pagesize=letter)
    styles = getSampleStyleSheet()
    elements = []
    
    elements.append(Paragraph("Annual Revenue Report", styles['Title']))
    elements.append(Spacer(1, 20))
    
    data = [
        ['Year', 'Revenue', 'Profit'],
        ['2022', '$10M', '$2M'],
        ['2023', '$12M', '$3M'],
        ['2024', '$15M', '$4M'],
    ]
    
    t = Table(data, colWidths=[100, 100, 100])
    t.setStyle(TableStyle([
        ('BACKGROUND', (0,0), (-1,0), colors.grey),
        ('TEXTCOLOR', (0,0), (-1,0), colors.whitesmoke),
        ('ALIGN', (0,0), (-1,-1), 'CENTER'),
        ('FONTNAME', (0,0), (-1,0), 'Helvetica-Bold'),
        ('BOTTOMPADDING', (0,0), (-1,0), 12),
        ('BACKGROUND', (0,1), (-1,-1), colors.beige),
        ('GRID', (0,0), (-1,-1), 1, colors.black)
    ]))
    
    elements.append(t)
    doc.build(elements)
    print(f"📄 Generated {path}")

def generate_technical_manual(path):
    c = canvas.Canvas(path, pagesize=letter)
    
    c.setFont("Helvetica-Bold", 14)
    c.drawString(72, 700, "Section 2.1: Server Configuration")
    
    c.setFont("Helvetica", 12)
    c.drawString(72, 670, "To download the latest package, visit our secure portal at:")
    
    # URL Edge Case
    c.setFont("Helvetica-Oblique", 12)
    c.drawString(72, 650, "https://www.kubernetes.io/docs/setup/")
    
    c.setFont("Helvetica", 12)
    c.drawString(72, 620, "Ensure that your firewall allows traffic on port 443.")
    
    # Bullet points edge case
    c.drawString(72, 590, "• Install dependencies")
    c.drawString(72, 570, "• Run the setup script")
    c.drawString(72, 550, "• Reboot the system")
    
    c.save()
    print(f"📄 Generated {path}")

def generate_multi_column_paper(path):
    c = canvas.Canvas(path, pagesize=letter)
    
    c.setFont("Helvetica-Bold", 16)
    c.drawCentredString(300, 750, "Quantum Entanglement in Deep Neural Networks")
    
    c.setFont("Helvetica", 10)
    # Left Column
    c.drawString(50, 700, "Abstract: This paper explores")
    c.drawString(50, 680, "the theoretical implications of")
    c.drawString(50, 660, "entanglement in multi-layer")
    c.drawString(50, 640, "perceptrons.")
    
    # Right Column
    c.drawString(320, 700, "1. Introduction")
    c.drawString(320, 680, "Traditional neural networks")
    c.drawString(320, 660, "operate on classical bit states.")
    c.drawString(320, 640, "We propose a quantum approach.")
    
    # Mathematical Equation Edge Case
    c.drawString(320, 610, "∑(x² + y²) = ∞")
    
    c.save()
    print(f"📄 Generated {path}")

def main():
    print("🚀 Initializing PDF Test Corpus Generation...")
    create_directories()
    
    # Generate mock PDFs for various edge cases
    generate_standard_book(os.path.join(BASE_DIR, "books", "history_book_with_hyphens.pdf"))
    generate_table_heavy_doc(os.path.join(BASE_DIR, "tables", "annual_revenue.pdf"))
    generate_technical_manual(os.path.join(BASE_DIR, "manuals", "kubernetes_setup.pdf"))
    generate_multi_column_paper(os.path.join(BASE_DIR, "research_papers", "quantum_paper_two_column.pdf"))
    
    # Create some dummy empty files for other extensions
    open(os.path.join(BASE_DIR, "markdown", "developer_notes.md"), 'w').write("# Developer Notes\n\n- Fix TTS bugs.\n")
    open(os.path.join(BASE_DIR, "html", "article.html"), 'w').write("<html><body><h1>Article</h1><p>Text.</p></body></html>")
    
    print("\n✅ Test Corpus Generation Complete. You can find the files in /backend/test_documents/")

if __name__ == "__main__":
    main()

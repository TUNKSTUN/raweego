import { useState } from "react";

export default function FAQAccordion({ items = [] }) {
  const [openIndex, setOpenIndex] = useState(null);

  const toggle = (i) => setOpenIndex(openIndex === i ? null : i);

  return (
    <div className="faq-accordion container">
      {items.map((it, i) => (
        <div className="faq-item" key={i}>
          <button
            className="faq-question"
            aria-expanded={openIndex === i}
            onClick={() => toggle(i)}
          >
            <span>{it.question}</span>
            <span className="faq-chevron">{openIndex === i ? "−" : "+"}</span>
          </button>

          <div
            className={`faq-answer ${openIndex === i ? "open" : ""}`}
            role="region"
            aria-hidden={openIndex === i ? "false" : "true"}
          >
            <div className="faq-answer-inner">{it.answer}</div>
          </div>
        </div>
      ))}
    </div>
  );
}

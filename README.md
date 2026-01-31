# **Metronome**

## **Overview**

A **metronome** is an essential tool for musicians, derived from the Ancient Greek terms $\mu\acute{\epsilon}\tau\rho o\nu$ (*métron*, "measure") and $\nu\acute{\epsilon}\mu\omega$ (*némo*, "I manage," or "I lead"). It is a device engineered to produce a precise, regular, and audible pulse, commonly set and measured in **beats per minute (BPM)**. This application serves as a modern, software-based iteration of this critical musical aid.

---

## **Historical Context and Function**

The concept of a device for regulating musical time is ancient, with early forms credited to the Andalusian polymath **Abbas ibn Firnas** (810–887). The modern mechanical metronome was formalized and patented by **Johann Maelzel** in 1815 under the title "Instrument/Machine for the Improvement of all Musical Performance, called Metronome." The 20th century saw the evolution into **electronic and software metronomes**.

The primary function of a metronome is to provide a reliable, consistent **tempo reference**. It is indispensable for:

* **Practice and Timing:** Musicians use it to develop and internalize a strong, regular sense of **rhythm and tempo**, crucial for accurate performance.
* **Composition and Directing:** Composers utilize it to accurately specify the desired **BPM** in a score. Conductors may use it to establish and communicate their preferred tempo for different sections of a piece.

---

## **Significance in Musical Performance**

While a metronome is a standard for **technical precision**, it is important to note the distinction between mechanical time and expressive musical time. Advanced performance often incorporates **rubato** (expressive, flexible timing) to convey emotion, meaning that a performance may not strictly align with every metronome click. However, the metronome remains the fundamental tool for grounding a musician's timing before expressive variations are applied.

---

**Source:** [Wikipedia: Metronome](https://en.wikipedia.org/wiki/Metronome)

**Pre-conditions:**
- Go
- Make
- Git
- Willing to learn

# Installation

1. **Go install**:
    ```bash
    go install github.com/leonamsimoes/metronome@latest
    ```

2. **Clone the repository**:
    ```bash
    git clone https://github.com/leonamsimoes/metronome.git
    cd metronome
    ```

    2a. **Install the project using Make**:
    ```bash
    make install
    ```

    3a. **Run the executable**:
    After building, you will have the `metronome` binary ready to use.

# Usage

**Example: (default)**
```bash
metronome
```

**Example: (with parameters)**
```bash
metronome -bpm=60 -beat=4
```

**Example: (helper)**
```bash
metronome -help
```
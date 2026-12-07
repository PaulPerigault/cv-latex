FROM texlive/texlive:latest AS builder

WORKDIR /workspace
COPY . .

RUN mkdir -p out && \
    cd cv && \
    for name in cv-entreprise cv-ecole cv-en; do \
      pdflatex -output-directory=../out -interaction=nonstopmode -halt-on-error "$name.tex" && \
      pdflatex -output-directory=../out -interaction=nonstopmode -halt-on-error "$name.tex" || exit 1; \
    done

FROM scratch AS export
COPY --from=builder /workspace/out/cv-*.pdf /

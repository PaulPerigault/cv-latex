FROM texlive/texlive:TL2025-historic@sha256:3d914d7a71f700f1f77a6f4a4b357f05254218befd0e2c3fed14e872475f63c5 AS builder

WORKDIR /workspace
COPY cv/ cv/
COPY assets/ assets/

RUN mkdir -p out && \
    cd cv && \
    for name in cv-entreprise cv-ecole cv-en; do \
      pdflatex -output-directory=../out -interaction=nonstopmode -halt-on-error "$name.tex" && \
      pdflatex -output-directory=../out -interaction=nonstopmode -halt-on-error "$name.tex" || exit 1; \
    done

FROM scratch AS export
COPY --from=builder /workspace/out/cv-*.pdf /workspace/out/cv-*.log /

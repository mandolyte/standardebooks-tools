#!/bin/sh
while read -r url; do
  # Skip empty lines
  # [[ -z "$url" ]] && continue

  # Extract the name after the last slash
  filename=$(basename "$url")

  # Convert to PDF using the extracted name
  echo "Converting: $url to ${filename}.pdf"
  # wkhtmltopdf "$url" "${filename}.pdf"
  
  chromium \
      --headless \
      --disable-gpu \
      --no-pdf-header-footer \
      --print-to-pdf="${filename}.pdf" \
      "$url"
  
done < urls.txt

location ^~ /__reseller/ {
    resolver 127.0.0.11 valid=10s ipv6=off;
    set $reseller_preview http://reseller-preview:8095;
    proxy_pass $reseller_preview;
    proxy_set_header Host $http_host;
    proxy_set_header X-Real-IP $remote_addr;
    proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    proxy_set_header X-Forwarded-Proto $scheme;
}
location = /__reseller-screenshots {
    return 302 /__reseller-screenshots/;
}
location ^~ /__reseller-screenshots/ {
    alias /opt/reseller-screenshots/;
    index index.html;
    add_header Cache-Control "no-cache" always;
}

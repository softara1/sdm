const http=require('http'),fs=require('fs');const f=process.argv[2];
http.createServer((q,s)=>{fs.appendFileSync(f,new Date().toISOString()+' '+decodeURIComponent(q.url)+'\n');s.writeHead(200,{'Access-Control-Allow-Origin':'*'});s.end('ok');}).listen(8126,'127.0.0.1');

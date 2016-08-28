Tsunag
======

Yay! This is the initial and just simple implementation of Tsunag server.
This version just relay TCP traffic requested on port 8080 of the server 
to the one of requested on port 12345.

For example, run the server on your shell:

    shell1> go run server/main.go

Then, connect to it from another shell:

    shell2> telnet localhost 12345
    Trying ::1...
    Connected to localhost.
    Escape character is '^]'.

On the third shell, try HTTP request on port 8080:

    shell3> curl http://localhost:8080

You'll get HTTP request on the second shell:

    shell2> telnet localhost 12345
    Trying ::1...
    Connected to localhost.
    Escape character is '^]'.
    GET / HTTP/1.1
    Host: localhost:8080
    User-Agent: curl/7.43.0
    Accept: */*

Ok, write response manually:

    shell2>
    HTTP/1.1 200 OK
    Content-Type: text/plain
    Content-Length: 2

    OK

Finally, you'll get the response on the third shell:

    shell3> curl http://localhost:8080
    OK

That's it!


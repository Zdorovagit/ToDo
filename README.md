# GO-based TODO app

## A simple GO-based pet-project aimed to pratice such skills as:
    1. HTTP REST Api for managing client-server connection
    2. Database integration for data persistency
    3. Token-based auth and cors for security
    4. SQL migrations for integrity and clean altering the whole Database

One of the main points is an architecture which is layered one. It was chosen due to its minimum level of boiler-plate, effective managing into clusters(cmd, internals, etc.) and to pratice a much harder Golang features such as 
interfaces. All needed data for Database and JWT token sign key is taken from .env file which ensures inability of others to steal tasks data and credentials. Last, but not the least is a Dockerfile which helps preventing any bugs 
or issues during runnin the same code on different machine.
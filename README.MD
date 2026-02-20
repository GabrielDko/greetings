# Saludos en Go

Este paquete proprociona una forma simple de obtener saludos personalizados en Go

## Instalación 
Ejecuta el siguiente comando para instalar el paquete:

```bash
go get -u github.com/GabrielDko/greetings
```

## Uso

Aquí tenés un ejemplo de cómo utilizar el paquete en tu códig:

```go
package main

import (
    "fmt"
    "github.com/GabrielDko/greetings"
)

func main(){
    message, err := greetings.Hello("Gabriel")

    if err != nil {
        fmt.Println("Ocurrió un error:", err)
        return
    }

    fmt.Println(message)
}
```

Este ejemplo importa el paquete de github y llama a la función hello con un saludo personalizado. Si ocure un error, se imprime un mensaje de error
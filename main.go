package main

import (
    "fmt"
    "gortc.io/stun"
    "net"
)

func main() {
    localPort := 3478                // Пример порта
    localIP := net.ParseIP("192.168.1.1") // Пример IP

    // Создание нового STUN клиента
    conn, err := stun.Dial("udp", fmt.Sprintf("%s:%d", localIP.String(), localPort))
    if err != nil {
        fmt.Println("Ошибка при подключении:", err)
        return
    }
    
    client, err := stun.NewClient(conn) // Создание клиента, возможно, нужно обработать ошибку
    if err != nil {
        fmt.Println("Ошибка при создании клиента:", err)
        return
    }

    // Настройка локального порта
    if err := client.ConfigurePort(localPort); err != nil {
        fmt.Println("Ошибка при настройке порта:", err)
        return
    }

    // Настройка локального IP
    if err := client.ConfigureIP(localIP); err != nil {
        fmt.Println("Ошибка при настройке IP:", err)
        return
    }

    // Проведение теста поведения
    behaviorTestResult, err := client.TestBehavior()
    if err != nil {
        fmt.Println("Ошибка при тестировании поведения:", err)
        return
    }

    // Обработка результата
    fmt.Println("Результат теста поведения:", behaviorTestResult)
}




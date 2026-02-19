#!/bin/bash

# Проверяем, какой аргумент передан
if [ "$1" == "openvpn" ]; then
    echo "Running OpenVPN setup..."

    # Выполняем Go программу для STUN запросов
    go run /home/user/nat-traversal-github-actions-openvpn-wireguard//main.go

    # Дополнительные команды для настройки OpenVPN
    # Например:
    # ./setup_openvpn.sh
elif [ "$1" == "wireguard" ]; then
    echo "Running WireGuard setup..."
    # Дополнительные команды для настройки WireGuard
    # Например:
    # ./setup_wireguard.sh
else
    echo "Unknown argument: $1"
    echo "Usage: $0 {openvpn|wireguard}"
    exit 1
fi


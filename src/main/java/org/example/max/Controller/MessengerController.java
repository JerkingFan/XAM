package org.example.max.Controller;

import org.example.max.Model.Message;
import org.springframework.web.bind.annotation.*;

import java.util.ArrayList;
import java.util.List;
import java.util.concurrent.CopyOnWriteArrayList;

@RestController
@RequestMapping("/api")
@CrossOrigin(origins = "*") // Разрешаем запросы с любого origin
public class MessengerController {
    // Потокобезопасный список сообщений
    private final List<Message> messages = new CopyOnWriteArrayList<>();

    @GetMapping("/messages")
    public List<Message> getMessages() {
        return new ArrayList<>(messages); // Возвращаем копию списка
    }

    @PostMapping("/messages")
        public Message addMessage(@RequestBody Message message) {
            // Простая валидация
            if (message.getSender() == null || message.getSender().trim().isEmpty() ||
                    message.getContent() == null || message.getContent().trim().isEmpty()) {
                throw new IllegalArgumentException("Sender and content must not be empty");
            }

        message.setSender(message.getSender().trim());
        message.setContent(message.getContent().trim());

        messages.add(message);
        return message;
    }

    @GetMapping("/messages/clear")
    public String clearMessages() {
        messages.clear();
        return "All messages cleared";
    }
}
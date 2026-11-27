import static spark.Spark.*;
import java.sql.*;

public class Main {
    public static void main(String[] args) {
        port(8001);
        try (Connection conn = DriverManager.getConnection("jdbc:sqlite:/data/auth.db")) {
            conn.createStatement().execute("CREATE TABLE IF NOT EXISTS sessions (id INTEGER PRIMARY KEY, user TEXT, token TEXT)");
        } catch (Exception e) { e.printStackTrace(); }

        get("/health", (req, res) -> {
            res.type("application/json");
            return "{\"status\":\"API Auth Funcionando\"}";
        });

        post("/login", (req, res) -> {
            res.type("application/json");
            // Validación simple: Si el JSON contiene "admin" y "1234"
            if(req.body().contains("admin") && req.body().contains("1234")) {
                try (Connection conn = DriverManager.getConnection("jdbc:sqlite:/data/auth.db")) {
                    conn.createStatement().execute("INSERT INTO sessions (user, token) VALUES ('admin', 'token-valido')");
                }
                return "{\"status\":\"credenciales_validas\"}";
            }
            res.status(401);
            return "{\"status\":\"credenciales_invalidas\"}";
        });
    }
}
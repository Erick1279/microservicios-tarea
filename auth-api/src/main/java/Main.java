import static spark.Spark.*;
import java.sql.*;
import java.io.File;
import java.util.*;
import software.amazon.awssdk.regions.Region;
import software.amazon.awssdk.services.dynamodb.DynamoDbClient;
import software.amazon.awssdk.services.dynamodb.model.*;

public class Main {
    public static void main(String[] args) {
        port(8001);
        String dbType = System.getenv().getOrDefault("DB_TYPE", "sqlite");
        DynamoDbClient ddb = null;

        if ("dynamodb".equalsIgnoreCase(dbType)) {
            String region = System.getenv().getOrDefault("AWS_REGION", "us-east-1");
            ddb = DynamoDbClient.builder().region(Region.of(region)).build();
        } else {
            new File("/data").mkdirs();
            try (Connection conn = DriverManager.getConnection("jdbc:sqlite:/data/auth.db")) {
                conn.createStatement().execute("CREATE TABLE IF NOT EXISTS sessions (id INTEGER PRIMARY KEY AUTOINCREMENT, user TEXT, token TEXT)");
            } catch (Exception e) { e.printStackTrace(); }
        }

        final DynamoDbClient dynamoClient = ddb;

        get("/health", (req, res) -> {
            res.type("application/json");
            return "{\"status\":\"API Auth Funcionando\",\"db\":\"" + dbType + "\"}\n";
        });

        post("/login", (req, res) -> {
            res.type("application/json");
            if (req.body() != null && req.body().contains("admin") && req.body().contains("1234")) {
                String sessionId = String.valueOf(System.currentTimeMillis());
                if ("dynamodb".equalsIgnoreCase(dbType)) {
                    Map<String, AttributeValue> item = new HashMap<>();
                    item.put("id", AttributeValue.builder().s(sessionId).build());
                    item.put("user", AttributeValue.builder().s("admin").build());
                    item.put("token", AttributeValue.builder().s("token-valido").build());
                    dynamoClient.putItem(PutItemRequest.builder().tableName("auth_table").item(item).build());
                } else {
                    try (Connection conn = DriverManager.getConnection("jdbc:sqlite:/data/auth.db")) {
                        conn.createStatement().execute("INSERT INTO sessions (user, token) VALUES ('admin', 'token-valido')");
                    }
                }
                return "{\"status\":\"credenciales_validas\",\"id\":\"" + sessionId + "\"}\n";
            }
            res.status(401);
            return "{\"status\":\"credenciales_invalidas\"}\n";
        });

        get("/sessions", (req, res) -> {
            res.type("application/json");
            List<String> list = new ArrayList<>();
            if ("dynamodb".equalsIgnoreCase(dbType)) {
                ScanResponse scan = dynamoClient.scan(ScanRequest.builder().tableName("auth_table").build());
                for (Map<String, AttributeValue> item : scan.items()) {
                    String id = item.containsKey("id") ? item.get("id").s() : "";
                    String user = item.containsKey("user") ? item.get("user").s() : "";
                    list.add("{\"id\":\"" + id + "\",\"user\":\"" + user + "\"}");
                }
            } else {
                try (Connection conn = DriverManager.getConnection("jdbc:sqlite:/data/auth.db");
                     ResultSet rs = conn.createStatement().executeQuery("SELECT id, user FROM sessions")) {
                    while (rs.next()) {
                        list.add("{\"id\":" + rs.getInt("id") + ",\"user\":\"" + rs.getString("user") + "\"}");
                    }
                }
            }
            return "[" + String.join(",", list) + "]\n";
        });
    }
}
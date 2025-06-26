import pika
import json
import logging
from typing import Callable, Any

logger = logging.getLogger(__name__)

class RabbitMQClient:
    def __init__(self, rabbitmq_uri):
        self.rabbitmq_uri = rabbitmq_uri
        self.connection = None
        self.channel = None
        self.connect()
    
    def connect(self):
        """Establish connection to RabbitMQ"""
        try:
            self.connection = pika.BlockingConnection(pika.URLParameters(self.rabbitmq_uri))
            self.channel = self.connection.channel()
            
            # Declare the AI queue
            self.channel.queue_declare(queue='ai_queue', durable=True)
            
            logger.info("Connected to RabbitMQ")
            
        except Exception as e:
            logger.error(f"Failed to connect to RabbitMQ: {e}")
            raise
    
    def declare_queue(self, queue_name, durable=True):
        """Declare a queue"""
        try:
            self.channel.queue_declare(queue=queue_name, durable=durable)
            logger.info(f"Queue '{queue_name}' declared")
        except Exception as e:
            logger.error(f"Failed to declare queue '{queue_name}': {e}")
    
    def publish_message(self, queue_name, message):
        """Publish a message to a queue"""
        try:
            message_body = json.dumps(message, default=str)
            
            self.channel.basic_publish(
                exchange='',
                routing_key=queue_name,
                body=message_body,
                properties=pika.BasicProperties(
                    delivery_mode=2,  # Make message persistent
                )
            )
            
            logger.info(f"Message published to queue '{queue_name}'")
            
        except Exception as e:
            logger.error(f"Failed to publish message to queue '{queue_name}': {e}")
    
    def start_consuming(self, queue_name, callback: Callable[[Any], None]):
        """Start consuming messages from a queue"""
        def message_callback(ch, method, properties, body):
            try:
                message = json.loads(body)
                callback(message)
                ch.basic_ack(delivery_tag=method.delivery_tag)
                
            except Exception as e:
                logger.error(f"Error processing message: {e}")
                # Reject message and don't requeue
                ch.basic_nack(delivery_tag=method.delivery_tag, requeue=False)
        
        try:
            self.channel.basic_qos(prefetch_count=1)
            self.channel.basic_consume(
                queue=queue_name,
                on_message_callback=message_callback
            )
            
            logger.info(f"Starting to consume messages from queue '{queue_name}'")
            self.channel.start_consuming()
            
        except Exception as e:
            logger.error(f"Error consuming messages from queue '{queue_name}': {e}")
    
    def stop_consuming(self):
        """Stop consuming messages"""
        if self.channel:
            self.channel.stop_consuming()
            logger.info("Stopped consuming messages")
    
    def close(self):
        """Close connection to RabbitMQ"""
        try:
            if self.channel and not self.channel.is_closed:
                self.channel.close()
            
            if self.connection and not self.connection.is_closed:
                self.connection.close()
            
            logger.info("RabbitMQ connection closed")
            
        except Exception as e:
            logger.error(f"Error closing RabbitMQ connection: {e}")
    
    def is_connected(self):
        """Check if connection is alive"""
        return (
            self.connection and 
            not self.connection.is_closed and 
            self.channel and 
            not self.channel.is_closed
        )
